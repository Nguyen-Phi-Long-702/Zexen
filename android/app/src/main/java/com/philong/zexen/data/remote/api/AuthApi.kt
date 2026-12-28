package com.philong.zexen.data.remote.api

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.POST

@Serializable
class LoginRequest(
    val email: String,
    val password: String,
    @SerialName("notice_version") val notice: String? = null
)

@Serializable
class RegisterRequest(
    val email: String,
    val password: String,
    @SerialName("invitation_code") val invitation: String,
    val username: String,
    @SerialName("display_name") val displayName: String,
    @SerialName("notice_version") val notice: String
)

@Serializable
class Challenge(
    @SerialName("challenge_id") val id: String,
    val nonce: String,
    @SerialName("expires_in") val ttl: Int
)

@Serializable
class GoogleRequest(
    @SerialName("challenge_id") val challengeId: String,
    val nonce: String,
    @SerialName("id_token") val idToken: String,
    @SerialName("invitation_code") val invitation: String? = null,
    val username: String? = null,
    @SerialName("notice_version") val notice: String? = null
)

@Serializable
class Account(
    val id: String,
    val username: String,
    @SerialName("display_name") val displayName: String,
    @SerialName("avatar_url") val avatar: String?
)

@Serializable
class Session(
    @SerialName("access_token") val access: String,
    @SerialName("refresh_token") val refresh: String,
    @SerialName("session_id") val id: String,
    @SerialName("expires_in") val ttl: Int,
    @SerialName("app_expires_at") val expires: String
)

@Serializable
class AuthResponse(
    val user: Account,
    val session: Session,
    @SerialName("email_ownership_verified") val verified: Boolean = false
)

@Serializable
class RefreshRequest(
    @SerialName("session_id") val id: String,
    @SerialName("refresh_token") val refresh: String
)

interface AuthApi {
    @POST("auth/refresh")
    suspend fun refresh(@Body request: RefreshRequest): Response<AuthResponse>

    @POST("auth/logout")
    suspend fun logout(@retrofit2.http.Tag credential: com.philong.zexen.data.session.LogoutCredential): Response<Unit>

    @POST("auth/challenge")
    suspend fun challenge(): Response<Challenge>

    @POST("auth/google")
    suspend fun google(@Body request: GoogleRequest): Response<AuthResponse>

    @POST("auth/login")
    suspend fun login(@Body request: LoginRequest): Response<AuthResponse>

    @POST("auth/register")
    suspend fun register(@Body request: RegisterRequest): Response<AuthResponse>
}
