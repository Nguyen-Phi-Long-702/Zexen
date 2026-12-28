package com.philong.zexen.data.remote.api

import android.os.SystemClock
import java.io.IOException
import java.time.ZonedDateTime
import java.time.format.DateTimeFormatter
import kotlinx.coroutines.*
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.*
import retrofit2.Response
import kotlin.random.Random

@Serializable
private class Envelope(val error: Problem)

@Serializable
class Problem(
    val code: String, private val message: String, val request_id: String,
    val retryable: Boolean, val details: JsonElement? = null
) {
    fun detail(key: String) = (details as? JsonObject)?.get(key) as? JsonPrimitive
    fun valid() = code.isNotBlank() && message.isNotBlank() && request_id.isNotBlank()
}

fun Response<*>.problem(): Problem? = errorBody()?.use {
    runCatching { Json.decodeFromString<Envelope>(it.string()).error.takeIf(Problem::valid) }.getOrNull()
}

internal fun Response<*>.retryAfter(): Long {
    val value = headers()["Retry-After"] ?: return 0
    if (value.all(Char::isDigit)) return (value.toLongOrNull() ?: Long.MAX_VALUE)
        .coerceAtMost(Long.MAX_VALUE / 1000) * 1000
    return runCatching {
        ZonedDateTime.parse(value, DateTimeFormatter.RFC_1123_DATE_TIME).toInstant().toEpochMilli() -
            System.currentTimeMillis()
    }.getOrDefault(Long.MAX_VALUE)
}

enum class Policy(val retries: Int) { Get(3), Desired(1), Events(1), Once(0) }

class Result<T>(val status: Int, val body: T?, val error: Problem?, val waitMs: Long = 0, val cached: Boolean = false)

class Retry(
    val now: () -> Long = SystemClock::elapsedRealtime,
    private val pause: suspend (Long) -> Unit = { delay(it) },
    private val jitter: () -> Long = { Random.nextLong(251) }
) {
    suspend fun <T> execute(
        policy: Policy, end: Long, valid: () -> Boolean = { true },
        refresh: (suspend () -> Boolean)? = null, send: suspend () -> Response<T>
    ): Result<T> {
        val deadline = if (policy == Policy.Events) minOf(end, now() + 30000) else end
        var refreshed = false
        var count = 0
        val timeout = Result<T>(408, null, null)
        while (valid() && now() < deadline) {
            currentCoroutineContext().ensureActive()
            val outcome = try {
                withTimeoutOrNull(deadline - now()) {
                    val response = send()
                    Result(response.code(), response.body(), response.problem(), response.retryAfter(),
                        response.raw().cacheResponse != null || response.headers()["Age"] != null)
                } ?: return timeout
            } catch (_: java.net.SocketTimeoutException) {
                Result<T>(408, null, null)
            } catch (_: IOException) {
                Result<T>(0, null, null)
            } catch (_: IllegalArgumentException) {
                Result<T>(-1, null, null)
            }
            currentCoroutineContext().ensureActive()
            if (!valid()) throw CancellationException()
            if (now() >= deadline) return timeout
            if (count >= policy.retries) return outcome
            if (outcome.status == 401 && !refreshed && refresh != null) {
                refreshed = true
                if (withTimeoutOrNull(deadline - now()) { refresh() } != true) return outcome
            } else {
                if (outcome.status !in listOf(0, 408, 429, 500, 502, 503, 504) ||
                    outcome.error?.retryable == false ||
                    outcome.error?.code in listOf("UPLOAD_BUDGET_PAUSED", "DEMO_BUDGET_PAUSED")
                ) return outcome
                val wait = maxOf(outcome.waitMs, (1000L shl count) + if (policy == Policy.Get) jitter() else 0)
                if (wait >= deadline - now()) return outcome
                pause(wait)
            }
            count++
        }
        if (!valid()) throw CancellationException()
        return timeout
    }
}

class WarmUp(private val api: HealthApi, private val retry: Retry = Retry()) {
    @Volatile private var lease: RuntimePolicy? = null
    @Volatile private var until = 0L
    fun policy() = lease?.takeIf { retry.now() < until }

    private fun validVersion(value: String) = value == "unreviewed" || runCatching {
        val id = java.util.UUID.fromString(value)
        id.version() == 4 && id.variant() == 2 && id.toString() == value
    }.getOrDefault(false)

    suspend fun connect(): Int {
        val end = retry.now() + 90000
        lease = null
        val health = retry.execute(Policy.Get, end) { api.health() }
        if (health.status != 200) return health.status
        if (health.body?.status != "ok") return -1
        var start = 0L
        val ready = retry.execute(Policy.Get, end) {
            start = retry.now()
            api.ready()
        }
        if (ready.status != 200) return ready.status
        val body = ready.body ?: return -1
        if (body.status != "ready" || body.policy.ttl != 60 || !validVersion(body.policy.version)) return -1
        if (body.policy.version == "unreviewed" && (body.policy.upload || body.policy.playback)) return -1
        until = start + 60000
        if (retry.now() < until && !ready.cached) lease = body.policy
        return 200
    }
}
