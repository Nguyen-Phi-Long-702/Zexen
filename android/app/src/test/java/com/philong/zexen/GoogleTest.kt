package com.philong.zexen

import com.philong.zexen.data.remote.api.GoogleRequest
import com.philong.zexen.di.NetworkModule
import com.philong.zexen.presentation.auth.GOOGLE_NOTICE
import com.philong.zexen.presentation.auth.nonceDigest
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.Protocol
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import okio.Buffer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class GoogleTest {
    @Test
    fun googleGetsLowercaseHexDigest() {
        assertEquals("ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", nonceDigest("abc"))
    }

    @Test
    fun freshLoginOmitsAdmissionFieldsAndUsesRawNonce() = runBlocking {
        var calls = 0
        val client = NetworkModule.client().newBuilder().addInterceptor { chain ->
            val request = chain.request()
            assertNull(request.header("Authorization"))
            assertEquals("POST", request.method)
            val body = if (calls++ == 0) {
                assertEquals("/api/v1/auth/challenge", request.url.encodedPath)
                """{"challenge_id":"c","nonce":"abc","expires_in":600}"""
            } else {
                assertEquals("/api/v1/auth/google", request.url.encodedPath)
                val buffer = Buffer()
                requireNotNull(request.body).writeTo(buffer)
                val fields = Json.parseToJsonElement(buffer.readUtf8()).jsonObject
                assertEquals("abc", fields.getValue("nonce").jsonPrimitive.content)
                val login = setOf("challenge_id", "nonce", "id_token")
                when (calls) {
                    2 -> assertEquals(login, fields.keys)
                    3 -> assertEquals(login + "notice_version", fields.keys)
                    else -> assertEquals(login + setOf("notice_version", "invitation_code", "username"), fields.keys)
                }
                """{"user":{"id":"a","username":"abc","display_name":"A","avatar_url":null},
                    "session":{"access_token":"test","refresh_token":"fixture","session_id":"b",
                    "expires_in":890,"app_expires_at":"2030-01-01T00:00:00Z"}}"""
            }
            Response.Builder().request(request).protocol(Protocol.HTTP_1_1)
                .code(200).message("OK").body(body.toResponseBody()).build()
        }.build()
        val api = NetworkModule.authApi(NetworkModule.retrofit(client))
        val challenge = requireNotNull(api.challenge().body())
        assertEquals(600, challenge.ttl)
        val login = api.google(GoogleRequest(challenge.id, challenge.nonce, "fixture"))
        assertEquals("A", login.body()?.user?.displayName)
        api.google(GoogleRequest("next", "abc", "fixture", notice = GOOGLE_NOTICE))
        api.google(GoogleRequest("new", "abc", "fixture", "invite", "abc", GOOGLE_NOTICE))
        assertEquals(4, calls)
    }
}
