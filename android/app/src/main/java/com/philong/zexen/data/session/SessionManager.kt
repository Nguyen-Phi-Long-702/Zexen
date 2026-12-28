package com.philong.zexen.data.session

import com.philong.zexen.data.remote.api.*
import com.philong.zexen.data.remote.api.Result
import java.io.IOException
import java.net.UnknownHostException
import java.time.Instant
import kotlinx.coroutines.*
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.serialization.json.JsonPrimitive
import okhttp3.Request
import retrofit2.Response

data class Owner(val userId: String, val generation: Long)
class SignedIn(val owner: Owner, val name: String, val google: Boolean)
enum class Logout { Confirmed, Pending, Unknown, Offline, CleanupFailed }

class LogoutCredential internal constructor(private val token: String) {
    internal fun attach(builder: Request.Builder) {
        builder.header("Authorization", "Bearer $token")
    }
}

class Permit internal constructor(
    private val valid: () -> Boolean,
    private val attach: (Request, Request.Builder) -> Boolean
) {
    fun active() = valid()
    fun authorize(request: Request, builder: Request.Builder) = valid() && attach(request, builder)
}

class SessionManager(
    private val api: AuthApi, private val store: CredentialStore,
    private val retry: Retry = Retry(), private val now: () -> Instant = Instant::now
) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val disk = Mutex()
    private val state = MutableStateFlow<SignedIn?>(null)
    val signedIn = state.asStateFlow()
    @Volatile private var binding: Binding? = null
    private var access: String? = null
    @Volatile private var accessEnd = 0L
    @Volatile private var appEnd = 0L
    @Volatile private var version = 0L
    private var flight: Deferred<Boolean>? = null
    private var expiry: Job? = null
    private var tasks = SupervisorJob()
    private var cleanup: Deferred<Boolean>? = null
    @Volatile var generation = 0L
        private set
    @Volatile var mediaGeneration = 0L
        private set
    @Volatile var feedGeneration = 0L
        private set

    @Synchronized fun active(owner: Owner) = state.value?.owner == owner &&
        owner.generation == generation && retry.now() < appEnd && binding?.valid(now()) == true

    @Synchronized internal fun sessionFor(owner: Owner): String {
        if (!active(owner)) throw CancellationException()
        return requireNotNull(binding).session
    }

    @Synchronized fun nextFeed(owner: Owner): Long {
        if (!active(owner)) throw CancellationException()
        return ++feedGeneration
    }

    @Synchronized fun nextMedia(owner: Owner): Long {
        if (!active(owner)) throw CancellationException()
        return ++mediaGeneration
    }

    @Synchronized fun track(owner: Owner, job: Job) {
        if (!active(owner)) throw CancellationException()
        mediaJobs.add(job)
        job.invokeOnCompletion { synchronized(this) { mediaJobs.remove(job) } }
    }
    private val mediaJobs = mutableSetOf<Job>()

    @Synchronized fun applyIfCurrent(owner: Owner, update: () -> Unit) {
        if (active(owner)) update()
    }

    private suspend fun reset(expected: Long): Boolean {
        val pending = synchronized(this) {
            if (expected != generation) return false
            generation++
            mediaGeneration++
            feedGeneration++
            state.value = null
            binding = null
            access = null
            expiry?.cancel()
            expiry = null
            flight?.cancel()
            flight = null
            tasks.cancel()
            tasks = SupervisorJob()
            val jobs = mediaJobs.toList()
            jobs.forEach { it.cancel() }
            val previous = cleanup
            scope.async {
                previous?.await()
                jobs.joinAll()
                runCatching { disk.withLock { store.clear() } }.isSuccess
            }.also { cleanup = it }
        }
        return pending.await()
    }

    private suspend fun publish(expected: Long, old: Binding?, result: AuthResponse, google: Boolean, start: Long): Boolean {
        val token = result.session
        val next = Binding(result.user.id, token.id, token.refresh, token.expires, google)
        val end = start + token.ttl * 1000L
        if (!next.valid(now()) || token.ttl <= 0 || end <= retry.now() || token.access.isEmpty() ||
            token.access.any { it !in '!'..'~' } || result.user.username.isBlank() || result.user.displayName.isBlank() ||
            old != null && (old.user != next.user || old.session != next.session ||
                Instant.parse(old.expires) != Instant.parse(next.expires))
        ) return false
        val previous = synchronized(this) { cleanup }
        if (previous?.await() == false) return false
        return withContext(Dispatchers.IO) {
            disk.withLock {
                if (expected != generation || binding !== old) return@withLock false
                try {
                    store.save(next)
                } catch (_: Exception) {
                    return@withLock false
                }
                synchronized(this@SessionManager) {
                    if (expected != generation || binding !== old) return@synchronized false
                    if (state.value == null) {
                        generation++
                        val stamp = generation
                        appEnd = retry.now() + java.time.Duration.between(now(), Instant.parse(next.expires)).toMillis()
                        expiry = scope.launch {
                            delay((appEnd - retry.now()).coerceAtLeast(0))
                            reset(stamp)
                        }
                    }
                    version++
                    accessEnd = end
                    access = token.access
                    binding = next
                    state.value = SignedIn(Owner(next.user, generation), result.user.displayName, google)
                    true
                }
            }
        }
    }

    suspend fun login(expected: Long, google: Boolean, register: Boolean,
                      send: suspend () -> Response<AuthResponse>): Result<Unit> {
        if (generation != expected || state.value != null || synchronized(this) { binding != null })
            throw CancellationException()
        val start = retry.now()
        val parent = synchronized(this) {
            if (expected != generation) throw CancellationException()
            tasks
        }
        val call = scope.async(parent) {
            retry.execute(Policy.Once, start + 30000, { generation == expected }, send = send)
        }
        val response = try { call.await() } finally { call.cancel() }
        val data = response.body
        val ok = response.status == if (register) 201 else 200
        if (ok && data != null && (google || !data.verified) && publish(expected, null, data, google, start))
            return Result(response.status, Unit, null)
        return Result(response.status, null, response.error, response.waitMs)
    }

    internal suspend fun cancelLogin(expected: Long) {
        if (generation == expected && state.value == null) reset(expected)
    }

    suspend fun prepare(): Boolean {
        val stamp = generation
        if (state.value != null || hasCredential) return true
        if (synchronized(this) { cleanup }?.await() == false) return false
        val saved = try {
            withContext(Dispatchers.IO) { disk.withLock { store.load() } } ?: return true
        } catch (cancel: CancellationException) {
            throw cancel
        } catch (_: Exception) {
            return reset(stamp)
        }
        if (!saved.valid(now())) return reset(stamp)
        synchronized(this) {
            if (stamp != generation) return false
            if (binding == null) binding = saved
        }
        return true
    }

    val hasCredential get() = binding != null

    suspend fun restore(): Boolean {
        if (!hasCredential && !prepare()) return false
        if (state.value != null || !hasCredential) return true
        val stamp = generation
        if (binding?.valid(now()) != true) return reset(stamp)
        return rotate(stamp, version) || synchronized(this) { binding == null && state.value == null }
    }

    private suspend fun rotate(stamp: Long, seen: Long): Boolean {
        val shared = synchronized(this) {
            val old = binding ?: return false
            if (stamp != generation || !old.valid(now())) return false
            if (seen != version) return true
            flight?.takeIf { !it.isCompleted } ?: scope.async {
                val start = retry.now()
                val response = retry.execute(Policy.Once, start + 30000, { stamp == generation }) {
                    api.refresh(RefreshRequest(old.session, old.refresh))
                }
                if (response.status == 401 && response.error?.code == "SESSION_INVALID") {
                    synchronized(this@SessionManager) { if (generation == stamp) flight = null }
                    reset(stamp)
                    false
                } else response.status == 200 && response.body != null &&
                    publish(stamp, old, response.body, old.google, start)
            }.also { flight = it }
        }
        return shared.await()
    }

    suspend fun request(owner: Owner, request: Request, policy: Policy, end: Long,
                        valid: () -> Boolean = { true }, send: suspend (Request) -> Response<String>): Result<String> {
        val parent = synchronized(this) {
            if (!active(owner)) throw CancellationException()
            tasks
        }
        val work = scope.async(parent) {
            val deadline = if (policy == Policy.Events) minOf(end, retry.now() + 30000) else end
            if (retry.now() >= deadline) return@async Result<String>(408, null, null)
            val safe = when (policy) {
                Policy.Get -> request.method == "GET" &&
                    (request.url.encodedPath !in listOf("/api/v1/feed", "/api/v1/feed/popular") ||
                        request.url.queryParameter("cursor") != null ||
                        runCatching { java.util.UUID.fromString(request.url.queryParameter("creation_id")) }.isSuccess)
                Policy.Desired -> request.method in listOf("PUT", "DELETE") && (request.body == null || request.body?.contentLength() == 0L)
                Policy.Events -> request.method == "POST" && request.url.encodedPath == "/api/v1/events" &&
                    request.body?.contentType()?.subtype == "json" && request.body?.isOneShot() == false
                Policy.Once -> false
            }
            var seen = synchronized(this@SessionManager) { version }
            val live = { active(owner) && valid() }
            if (!live()) throw CancellationException()
            if (retry.now() >= accessEnd && withTimeoutOrNull(deadline - retry.now()) {
                    rotate(owner.generation, seen)
                } != true) return@async Result<String>(503, null, null)
            retry.execute(if (safe) policy else Policy.Once, deadline, live, { rotate(owner.generation, seen) }) {
                val permit = Permit(live) { _, builder ->
                    synchronized(this@SessionManager) {
                        if (!active(owner)) false else {
                            seen = version
                            builder.header("Authorization", "Bearer $access")
                            true
                        }
                    }
                }
                send(request.newBuilder().tag(Permit::class.java, permit).build())
            }
        }
        return try { work.await() } finally { work.cancel() }
    }

    suspend fun logout(expected: Long): Logout {
        val captured = synchronized(this) {
            if (generation != expected) return Logout.Unknown
            access
        }
        if (!reset(expected)) return Logout.CleanupFailed
        if (captured == null) return Logout.Unknown
        return try {
            val result = api.logout(LogoutCredential(captured))
            val error = result.problem()
            when {
                result.code() == 204 -> Logout.Confirmed
                result.code() == 503 && error?.code == "AUTH_REVOCATION_PENDING" && !error.retryable &&
                    error.detail("app_session_revoked") == JsonPrimitive(true) -> Logout.Pending
                else -> Logout.Unknown
            }
        } catch (_: UnknownHostException) {
            Logout.Offline
        } catch (_: IOException) {
            Logout.Unknown
        } catch (_: IllegalArgumentException) {
            Logout.Unknown
        }
    }
}
