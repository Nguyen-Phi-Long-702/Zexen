package com.philong.zexen.di

import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import javax.inject.Singleton
import okhttp3.OkHttpClient
import java.net.UnknownHostException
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
                    Thread.sleep(3500)
                    if (attempt.incrementAndGet() <= 4) throw UnknownHostException()
                    200 to """{"status":"ok"}"""
                }
                "ready" -> 200 to """{"status":"ready","runtime_policy":{"version":"unreviewed",
                    "upload_allowed":false,"playback_allowed":false,"lease_ttl_seconds":60}}"""
                "login", "refresh" -> 200 to """{"user":{"id":"$user","username":"fixture","display_name":"Tài khoản thử","avatar_url":null},
                    "session":{"access_token":"${UUID.randomUUID()}","refresh_token":"${UUID.randomUUID()}",
                    "session_id":"$session","expires_in":120,"app_expires_at":"$end"}}"""
                "logout" -> 503 to """{"error":{"code":"AUTH_REVOCATION_PENDING","message":"pending",
                    "request_id":"fixture","retryable":false,"details":{"app_session_revoked":true}}}"""
                else -> 503 to "{}"
            }
            Response.Builder().request(request).protocol(Protocol.HTTP_1_1).code(status)
                .message("fixture").body(payload.toResponseBody()).build()
        }.build()

    private val attempt = AtomicInteger()
    private val user = UUID.randomUUID()
    private val session = UUID.randomUUID()
    private val end = Instant.now().plusSeconds(3600)
}
