package com.philong.zexen.data.remote.api

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import retrofit2.Response
import retrofit2.http.GET

@Serializable
data class HealthResponse(val status: String)

@Serializable
class RuntimePolicy(
    val version: String,
    @SerialName("upload_allowed") val upload: Boolean,
    @SerialName("playback_allowed") val playback: Boolean,
    @SerialName("lease_ttl_seconds") val ttl: Int
)

@Serializable
class Ready(val status: String, @SerialName("runtime_policy") val policy: RuntimePolicy)

interface HealthApi {
    @GET("health")
    suspend fun health(): Response<HealthResponse>

    @GET("ready")
    suspend fun ready(): Response<Ready>
}
