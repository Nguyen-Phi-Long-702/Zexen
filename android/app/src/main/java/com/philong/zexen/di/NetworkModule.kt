package com.philong.zexen.di

import com.philong.zexen.data.remote.api.AuthApi
import com.philong.zexen.data.remote.api.HealthApi
import com.philong.zexen.data.session.*
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import java.io.IOException
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import javax.inject.Singleton
import kotlinx.serialization.json.Json
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory

private val origin = "https://zexen.onrender.com/api/v1/".toHttpUrl()
private class Attempt(val sent: AtomicBoolean = AtomicBoolean())

@Module
@InstallIn(SingletonComponent::class)
object NetworkModule {
    @Provides
    @Singleton
    fun client(): OkHttpClient = OkHttpClient.Builder()
        .followRedirects(false)
        .followSslRedirects(false)
        .retryOnConnectionFailure(false)
        .callTimeout(30, TimeUnit.SECONDS)
        .readTimeout(25, TimeUnit.SECONDS)
        .addInterceptor { chain ->
            val request = chain.request()
            val url = request.url
            val local = url.scheme == origin.scheme && url.host == origin.host && url.port == origin.port &&
                url.encodedPath.startsWith(origin.encodedPath) && request.header("Host") == null
            val route = url.encodedPath.removePrefix(origin.encodedPath)
            val builder = request.newBuilder().removeHeader("Authorization").tag(Attempt::class.java, Attempt())
            val permit = request.tag(Permit::class.java)
            if (local && route == "auth/logout" && request.method == "POST" && permit == null) {
                request.header("Authorization")?.let { builder.header("Authorization", it) }
            } else if (permit != null) {
                if (!local || route.startsWith("auth/") || route in listOf("health", "ready") ||
                    '%' in route || route.startsWith("/") || !permit.authorize(request, builder)
                ) throw IOException("Invalid session request")
            }
            chain.proceed(builder.build())
        }
        .addNetworkInterceptor { chain ->
            // OkHttp có thể tự gửi lại 503 Retry-After: 0 hoặc 421 ngay cả khi tắt retry kết nối.
            val request = chain.request()
            if (request.tag(Attempt::class.java)?.sent?.compareAndSet(false, true) != true ||
                request.tag(Permit::class.java)?.active() == false
            ) throw IOException("Request cancelled")
            chain.proceed(request)
        }
        .build()

    @Provides
    @Singleton
    fun retrofit(client: OkHttpClient): Retrofit = Retrofit.Builder()
        .baseUrl(origin)
        .client(client)
        .addConverterFactory(Json.asConverterFactory("application/json".toMediaType()))
        .build()

    @Provides
    @Singleton
    fun healthApi(retrofit: Retrofit): HealthApi = retrofit.create(HealthApi::class.java)

    @Provides
    fun authApi(retrofit: Retrofit): AuthApi = retrofit.create(AuthApi::class.java)

    @Provides
    @Singleton
    fun sessions(api: AuthApi, store: KeystoreStore) = SessionManager(api, store)
}
