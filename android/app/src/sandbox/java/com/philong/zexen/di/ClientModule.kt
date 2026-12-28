package com.philong.zexen.di

import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import javax.inject.Singleton
import okhttp3.OkHttpClient
import kotlinx.serialization.json.*
import okio.Buffer
import okio.buffer
import com.philong.zexen.presentation.auth.*
import java.time.Instant
import java.util.UUID
import java.util.concurrent.atomic.AtomicInteger
import okhttp3.Protocol
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody

@Module
@InstallIn(SingletonComponent::class)
object ClientModule {
    @Provides
    @Singleton
    fun client(): OkHttpClient = NetworkModule.client().newBuilder()
        .addInterceptor { chain ->
            val request = chain.request()
            val (status, payload) = when (request.url.pathSegments.last()) {
                "health" -> {
                    Thread.sleep(1200)
                    if (attempt.incrementAndGet() <= 4) throw java.net.UnknownHostException()
                    200 to """{"status":"ok"}"""
                }
                "ready" -> 200 to """{"status":"ready","runtime_policy":{"version":"$review",
                    "upload_allowed":true,"playback_allowed":false,"lease_ttl_seconds":60}}"""
                "feed" -> error(503, "DEMO_BUDGET_PAUSED")
                "upload" -> {
                    val id = requireNotNull(request.header("Idempotency-Key"))
                    val body = requireNotNull(request.body) as okhttp3.MultipartBody
                    require(body.parts.size == 4)
                    val sink = okio.blackholeSink().buffer()
                    sink.use { body.writeTo(it) }
                    val video = uploads.getOrPut(user to id) { UUID.randomUUID().toString() }
                    202 to """{"video":{"id":"$video","upload_request_id":"$id","status":"PROCESSING","embedding_status":"PENDING"}}"""
                }
                "challenge" -> {
                    val id = UUID.randomUUID().toString()
                    val nonce = UUID.randomUUID().toString()
                    challenges[id] = nonce
                    200 to """{"challenge_id":"$id","nonce":"$nonce","expires_in":600}"""
                }
                "login", "register", "google", "refresh" -> {
                    val buffer = Buffer()
                    requireNotNull(request.body).writeTo(buffer)
                    val body = Json.parseToJsonElement(buffer.readUtf8()).jsonObject
                    fun field(key: String) = body[key]?.jsonPrimitive?.content
                    val google = field("id_token")?.substringBefore('.')
                    val registration = field("invitation_code")
                    val email = field("email")?.substringBefore('@')
                    val version = field("notice_version")
                    val nonce = field("nonce").orEmpty()
                    when {
                        google != null && (challenges.remove(field("challenge_id").orEmpty()) != nonce ||
                            field("id_token") != "$google.${nonceDigest(nonce)}") -> error(401, "INVALID_TOKEN")
                        google == "3" || email == "blocked" -> error(403, "ACCESS_NOT_AVAILABLE")
                        google == "4" || email == "update" -> error(403, "NOTICE_ACCEPTANCE_REQUIRED", "next")
                        google == "0" && registration == null || registration in listOf("expired", "used", "wrong") ->
                            error(403, "REGISTRATION_NOT_AVAILABLE")
                        field("username") == "taken" -> error(409, "USERNAME_UNAVAILABLE")
                        (registration != null || google == "2" || email == "renew") && version != packagedNotice ->
                            error(403, "NOTICE_ACCEPTANCE_REQUIRED", packagedNotice)
                        email == "limited" -> error(429, "RATE_LIMITED")
                        email == "pause" -> error(503, "UNAVAILABLE")
                        email == "offline" -> throw java.net.UnknownHostException()
                        email == "timeout" -> throw java.net.SocketTimeoutException()
                        else -> {
                            val restored = field("refresh_token")?.split('|')
                            if (restored == null) {
                                session = UUID.randomUUID()
                                user = UUID.nameUUIDFromBytes((email ?: "google$google").toByteArray())
                                end = Instant.now().plusSeconds(3600)
                            } else if (restored.size == 5 && restored[0] == "fixture" && restored[2] == field("session_id")) {
                                user = UUID.fromString(restored[1])
                                session = UUID.fromString(restored[2])
                                end = Instant.parse(restored[3])
                            }
                            (if (registration == null) 200 else 201) to """{"user":{"id":"$user","username":"fixture","display_name":"Tài khoản thử","avatar_url":null},
                                "session":{"access_token":"${UUID.randomUUID()}","refresh_token":"fixture|$user|$session|$end|${UUID.randomUUID()}",
                                "session_id":"$session","expires_in":120,"app_expires_at":"$end"}}"""
                        }
                    }
                }
                "logout" -> 503 to """{"error":{"code":"AUTH_REVOCATION_PENDING","message":"pending",
                    "request_id":"fixture","retryable":false,"details":{"app_session_revoked":true}}}"""
                else -> {
                    val id = request.url.pathSegments.last()
                    val video = uploads[user to id]
                    when {
                        request.method == "GET" && request.url.pathSegments.dropLast(1).last() == "uploads" && video != null ->
                            200 to """{"video_id":"$video","upload_request_id":"$id","resource":{"kind":"VIDEO","id":"$video"},
                                "state":"SUCCEEDED","status":"PUBLISHED","cleanup_pending":false}"""
                        request.method == "DELETE" && uploads.entries.removeIf { it.key.first == user && it.value == id } ->
                            202 to """{"video_id":"$id","status":"DELETED","cleanup_pending":true}"""
                        else -> error(404, "NOT_FOUND")
                    }
                }
            }
            Response.Builder().request(request).protocol(Protocol.HTTP_1_1).code(status)
                .apply { if (status == 429) header("Retry-After", "12") }
                .message("fixture").body(payload.toResponseBody()).build()
        }.build()

    private fun error(status: Int, code: String, version: String? = null) =
        status to """{"error":{"code":"$code","message":"fixture","request_id":"fixture",
            "retryable":false,"details":{"current_notice_version":"$version"}}}"""

    private val challenges = java.util.concurrent.ConcurrentHashMap<String, String>()
    private val review = UUID.randomUUID()
    private val uploads = java.util.concurrent.ConcurrentHashMap<Pair<UUID,String>,String>()
    private val attempt = AtomicInteger()
    private var user = UUID.randomUUID()
    private var session = UUID.randomUUID()
    private var end = Instant.now().plusSeconds(3600)
}
