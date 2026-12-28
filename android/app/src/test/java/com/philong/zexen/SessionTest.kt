package com.philong.zexen

import com.philong.zexen.data.remote.api.*
import com.philong.zexen.data.session.*
import com.philong.zexen.di.NetworkModule
import java.io.IOException
import java.net.SocketTimeoutException
import java.net.UnknownHostException
import java.time.Instant
import java.util.UUID
import java.util.concurrent.atomic.AtomicInteger
import kotlinx.coroutines.*
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import okhttp3.*
import okhttp3.ResponseBody.Companion.toResponseBody
import okio.Buffer
import org.junit.Assert.*
import org.junit.Test
import retrofit2.Response

class SessionTest {
    private val a = UUID.randomUUID().toString()
    private val b = UUID.randomUUID().toString()
    private val sid = UUID.randomUUID().toString()
    private val now = Instant.parse("2030-01-01T00:00:00Z")
    private val end = now.plusSeconds(604800).toString()
    private var clock = 0L
    private val retry = Retry({ clock }, { clock += it }, { 0 })
    @Volatile private var saved: Binding? = null
    private var broken = false
    private val store = object : CredentialStore {
        override fun load() = saved
        override fun clear() { saved = null }
        override fun save(value: Binding) {
            if (broken) throw IOException()
            saved = value
        }
    }
    private val rotations = AtomicInteger()
    private var user = a
    private var reply: () -> Pair<Int, String> = { 200 to json() }
    private var signOut: () -> Pair<Int, String> = { 204 to "" }
    private var business: (Request) -> Int = { 200 }
    private fun json(id: String = user, session: String = sid, expires: String = end, token: String = "at${rotations.get()}") =
        """{"user":{"id":"$id","username":"abc","display_name":"Name","avatar_url":null},
        "session":{"access_token":"$token","refresh_token":"rt${rotations.get()}","session_id":"$session",
        "expires_in":17,"app_expires_at":"$expires"}}"""
    private fun error(code: String, revoked: Boolean = false) =
        """{"error":{"code":"$code","message":"error","request_id":"id","retryable":false,
        "details":{"app_session_revoked":$revoked}}}"""

    private val client = NetworkModule.client().newBuilder().addInterceptor { chain ->
        val r = chain.request()
        val (status, body) = when (r.url.encodedPath.substringAfter("/api/v1/")) {
            "auth/refresh" -> {
                check(r.header("Authorization") == null)
                val buffer = Buffer()
                r.body!!.writeTo(buffer)
                check(Json.parseToJsonElement(buffer.readUtf8()).jsonObject.keys == setOf("session_id","refresh_token"))
                rotations.incrementAndGet()
                reply()
            }
            "auth/logout" -> {
                check(r.header("Authorization") == "Bearer at0" && r.body?.contentLength() == 0L)
                signOut()
            }
            "auth/login", "auth/google" -> 200 to json()
            "auth/register" -> 201 to json()
            else -> business(r) to "ok"
        }
        okhttp3.Response.Builder().request(r).protocol(Protocol.HTTP_1_1).code(status).message("test")
            .body(body.toResponseBody()).build()
    }.build()
    private val api = NetworkModule.authApi(NetworkModule.retrofit(client))
    private fun manager() = SessionManager(api, store, retry) { now }
    private val sessions = manager()
    private suspend fun login(google: Boolean = false, register: Boolean = false): Owner {
        val answer = sessions.login(sessions.generation, google, register) {
            when {
                google -> api.google(GoogleRequest("id", "nonce", "fixture"))
                register -> api.register(RegisterRequest("a", "b", "c", "abc", "A", "v"))
                else -> api.login(LoginRequest("a", "b"))
            }
        }
        check(answer.body != null)
        return sessions.signedIn.value!!.owner
    }

    private val get = Request.Builder().url("https://zexen.onrender.com/api/v1/profile").build()
    private suspend fun request(owner: Owner, r: Request = get) =
        sessions.request(owner, r, Policy.Get, clock + 30000) {
            client.newCall(it).execute().use { raw ->
                if (raw.isSuccessful) Response.success("ok") else Response.error(raw.code, "".toResponseBody())
            }
        }

    @Test(timeout = 15000) fun admissionAndNewGeneration() = runBlocking {
        val first = login()
        assertEquals(Logout.Confirmed, sessions.logout(first.generation))
        assertNull(saved)
        val second = login(register = true)
        assertFalse(sessions.active(first))
        assertNotEquals(first, second)
        sessions.logout(second.generation)
        login(google = true)
        assertTrue(saved!!.google)
    }

    @Test(timeout = 15000) fun coldStartValidInvalidAndTemporary() = runBlocking {
        login()
        reply = { throw UnknownHostException() }
        assertFalse(manager().restore())
        assertNotNull(saved)
        reply = { 503 to error("SERVICE_UNAVAILABLE") }
        assertFalse(manager().restore())
        assertNotNull(saved)
        reply = { 200 to json() }
        val next = manager()
        assertTrue(next.restore())
        assertEquals(a, next.signedIn.value!!.owner.userId)
        assertTrue(saved!!.refresh == "rt3" && saved!!.expires == end && saved!!.session == sid)
        reply = { 401 to error("SESSION_INVALID") }
        assertTrue(manager().restore())
        assertNull(saved)
    }

    @Test(timeout = 15000) fun badBindingNeverDispatches() = runBlocking {
        for (value in listOf(Binding(a,sid,"x",now.toString(),false), Binding("",sid,"x",end,false),
            Binding(a,"","x",end,false), Binding(a,sid,"","bad",false))) {
            saved = value
            assertTrue(manager().restore())
            assertNull(saved)
        }
        assertEquals(0, rotations.get())
    }

    @Test(timeout = 15000) fun rejectMismatchesAndLostAck() = runBlocking {
        login()
        val original = saved
        for (payload in listOf(json(id = b), json(session = b), json(expires = now.plusSeconds(60).toString()),
            json(token = ""), "{}", "not-json")) {
            reply = { 200 to payload }
            assertFalse(manager().restore())
            assertSame(original, saved)
        }
        reply = { throw SocketTimeoutException() }
        assertFalse(manager().restore())
        assertSame(original, saved)
        broken = true
        reply = { 200 to json() }
        assertFalse(manager().restore())
        assertSame(original, saved)
    }

    @Test(timeout = 15000) fun concurrentUnauthorizedAndLateResponse() = runBlocking {
        val owner = login()
        business = { if (it.header("Authorization") == "Bearer at0") 401 else 200 }
        withTimeout(5000) {
            List(20) { async(Dispatchers.Default) { request(owner).status } }.awaitAll().forEach { assertEquals(200,it) }
        }
        assertEquals(1, rotations.get())
        clock = 17000
        assertEquals(200, request(owner).status)
        assertEquals(2, rotations.get())
        business = { 401 }
        assertEquals(401, request(owner).status)
        assertEquals(3, rotations.get())
    }

    @Test(timeout = 15000) fun noReplayOnUnsafePost() = runBlocking {
        val owner = login()
        val post = get.newBuilder().post(MultipartBody.Builder().addFormDataPart("k","v").build()).build()
        var calls = 0
        business = { calls++; 401 }
        assertEquals(401, request(owner, post).status)
        business = { calls++; throw IOException() }
        assertEquals(0, request(owner, post).status)
        assertEquals(2,calls)
        assertEquals(0, rotations.get())
    }

    @Test(timeout = 15000) fun logoutOutcomes() = runBlocking {
        for ((status, result) in listOf(0 to Logout.Offline, 408 to Logout.Unknown,
            503 to Logout.Unknown, 504 to Logout.Pending, 204 to Logout.Confirmed)) {
            val owner = login()
            signOut = {
                when (status) {
                    0 -> throw UnknownHostException()
                    408 -> throw SocketTimeoutException()
                    504 -> 503 to error("AUTH_REVOCATION_PENDING", true)
                    else -> status to error("SERVICE_UNAVAILABLE")
                }
            }
            assertEquals(result, sessions.logout(owner.generation))
            assertNull(saved)
            assertFalse(sessions.active(owner))
        }
    }

    @Test(timeout = 15000) fun responseAndMediaAfterSwitch() = runBlocking {
        val owner = login()
        val entered = CompletableDeferred<Unit>()
        val late = CompletableDeferred<Unit>()
        var leaked = false
        val job = launch(start = CoroutineStart.UNDISPATCHED) { awaitCancellation() }
        sessions.track(owner, job)
        val task = launch {
            sessions.request(owner, get, Policy.Get, 10000) {
                entered.complete(Unit)
                withContext(NonCancellable) { late.await() }
                Response.success("A")
            }
            leaked = true
        }
        withTimeout(5000) { entered.await() }
        sessions.logout(owner.generation)
        assertTrue(job.isCancelled)
        user = b
        val second = login()
        late.complete(Unit)
        task.join()
        sessions.applyIfCurrent(owner) { leaked = true }
        assertFalse(leaked)
        assertTrue(sessions.active(second))
        assertEquals(b, saved!!.user)
    }

    @Test(timeout = 15000) fun refreshAndLoginCannotRestoreAfterLogout() = runBlocking {
        val entered = CompletableDeferred<Unit>()
        val done = java.util.concurrent.CountDownLatch(1)
        val first = login()
        reply = {
            entered.complete(Unit)
            done.await(5, java.util.concurrent.TimeUnit.SECONDS)
            200 to json(id = a)
        }
        business = { 401 }
        val pending = launch { request(first) }
        withTimeout(5000) { entered.await() }
        sessions.logout(first.generation)
        user = b
        val second = login()
        done.countDown()
        pending.join()
        assertTrue(sessions.active(second))
        assertEquals(b, saved!!.user)

        val fresh = manager()
        val late = CompletableDeferred<Response<AuthResponse>>()
        val login = launch(start = CoroutineStart.UNDISPATCHED) {
            fresh.login(0, false, false) { withContext(NonCancellable) { late.await() } }
        }
        fresh.logout(0)
        late.complete(Response.success(Json.decodeFromString<AuthResponse>(json())))
        login.join()
        assertNull(fresh.signedIn.value)
        assertNull(saved)
    }

    @Test(timeout = 15000) fun cancelOneWaiterKeepsRefreshForOthers() = runBlocking {
        val owner = login()
        val entered = CompletableDeferred<Unit>()
        val done = java.util.concurrent.CountDownLatch(1)
        reply = {
            entered.complete(Unit)
            done.await(5, java.util.concurrent.TimeUnit.SECONDS)
            200 to json()
        }
        business = { if (it.header("Authorization") == "Bearer at0") 401 else 200 }
        val first = launch { request(owner) }
        withTimeout(5000) { entered.await() }
        val second = async { request(owner) }
        first.cancelAndJoin()
        done.countDown()
        assertEquals(200, second.await().status)
        assertEquals(1, rotations.get())
    }

    @Test(timeout = 15000) fun apiOnlyAndNoRedirect() = runBlocking {
        val owner = login()
        var received = 0
        business = { received++; check(it.header("Authorization") == "Bearer at0"); 302 }
        assertEquals(302, request(owner).status)
        for (url in listOf("https://cdn.example.invalid/api/v1/profile",
            "https://zexen.onrender.com.invalid/api/v1/profile",
            "https://zexen.onrender.com:444/api/v1/profile", "http://zexen.onrender.com/api/v1/profile",
            "https://zexen.onrender.com/api/v1/ready", "https://zexen.onrender.com/api/v1/auth/login")) {
            val r = get.newBuilder().url(url).build()
            assertEquals(0, sessions.request(owner, r, Policy.Once, 30000) {
                client.newCall(it).execute().use { Response.success("unexpected") }
            }.status)
        }
        assertEquals(1, received)
    }

    @Test(timeout = 15000) fun budgetOverridesAndRetryAfter() = runBlocking {
        var calls = 0
        fun unavailable(code: String, status: Int): Response<String> {
            calls++
            val raw = okhttp3.Response.Builder().request(get).protocol(Protocol.HTTP_1_1).code(status)
                .header("Retry-After","3").message("test").build()
            return Response.error(error(code).replace("false", "true").toResponseBody(), raw)
        }
        for (code in listOf("UPLOAD_BUDGET_PAUSED","DEMO_BUDGET_PAUSED")) {
            assertEquals("id", retry.execute(Policy.Get,30000) { unavailable(code,503) }.error?.request_id)
        }
        assertEquals(2,calls)
        retry.execute(Policy.Get, 30000) { unavailable("RATE_LIMITED",429) }
        assertEquals(10000L,clock)
        assertEquals(6,calls)
        for (policy in listOf(Policy.Desired,Policy.Events)) {
            retry.execute(policy, clock + 30000) { unavailable("SERVICE_UNAVAILABLE",503) }
        }
        assertEquals(10,calls)
        val malformed = retry.execute<String>(Policy.Get, clock + 30000) {
            Response.error(431,"<html>".toResponseBody())
        }
        assertEquals(431, malformed.status)
        assertNull(malformed.error)
    }

    @Test(timeout = 15000) fun invalidSessionVersusOffline() = runBlocking {
        val owner = login()
        business = { 401 }
        reply = { throw SocketTimeoutException() }
        request(owner)
        assertTrue(sessions.active(owner))
        reply = { 503 to error("SERVICE_UNAVAILABLE") }
        request(owner)
        assertTrue(sessions.active(owner))
        reply = { 401 to "{}" }
        request(owner)
        assertTrue(sessions.active(owner))
        reply = { 401 to error("SESSION_INVALID") }
        runCatching { request(owner) }
        assertFalse(sessions.active(owner))
        withTimeout(2000) { while (saved != null) delay(10) }
    }
}
