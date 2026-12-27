package com.philong.zexen.data.remote.api

import kotlinx.serialization.Serializable
import retrofit2.http.GET

@Serializable
data class HealthResponse(val status: String)

interface HealthApi {
    @GET("health")
    suspend fun health(): HealthResponse
}
