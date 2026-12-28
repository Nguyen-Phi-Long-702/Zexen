package com.philong.zexen

import com.philong.zexen.data.remote.api.LoginRequest
import com.philong.zexen.data.remote.api.RegisterRequest
import com.philong.zexen.di.NetworkModule
import com.philong.zexen.presentation.auth.*
import com.philong.zexen.presentation.auth.points
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.Protocol
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import okio.Buffer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Test

class EmailTest {
    @Test fun inputsAndVersion() {
        assertEquals(null, packagedNotice)
        assertFalse(noticeMatches(null, null))
        assertFalse(noticeMatches("new", "old"))
        assertEquals(true, noticeMatches("new", "new"))
        assertEquals(true, validEmail("  a+b@demo.example  "))
        listOf("a@", "@host", "a@@x.y", ".a@host.org", "a@-b.org", "a b@x.org").forEach {
            assertFalse(validEmail(it))
        }
        assertFalse(validUsername("ab"))
        assertFalse(validUsername("đẹp"))
        assertEquals(true, validUsername("A_1"))
        assertFalse(validUsername("x".repeat(21)))
        assertFalse(validName(" "))
        assertFalse(validName("A\u0000"))
        assertEquals(true, validName("A\u0301".repeat(50)))
        assertFalse(validName("x".repeat(51)))
    }
    @Test
    fun nameUsesNormalizedCodePoints() {
        assertEquals("Á", displayName(" A\u0301 "))
        assertEquals(50, displayName("A\u0301".repeat(49) + "\uD801\uDC00").points())
        assertEquals(51, displayName("A\u0301".repeat(51)).points())
    }

    @Test
    fun onlyExplicitAcceptanceSendsNotice() = runBlocking {
        var count = 0
        val fake = NetworkModule.client().newBuilder().addInterceptor { chain ->
            val request = chain.request()
            val path = if (count == 2) "register" else "login"
            assertEquals("POST", request.method)
            assertEquals("https://zexen.onrender.com/api/v1/auth/$path", request.url.toString())
            assertNull(request.header("Authorization"))
            val buffer = Buffer()
            requireNotNull(request.body).writeTo(buffer)
            val json = Json.parseToJsonElement(buffer.readUtf8()).jsonObject
            assertEquals(" pass123", json.getValue("password").jsonPrimitive.content)
            if (count == 0) assertFalse("notice_version" in json)
            else assertEquals("fixture-v1", json.getValue("notice_version").jsonPrimitive.content)
            assertEquals(count == 2, "invitation_code" in json)
            count++
            val response = """
                {"user":{"id":"a","username":"abc","display_name":"A","avatar_url":null},
                 "session":{"access_token":"test","refresh_token":"fixture","session_id":"b",
                 "expires_in":890,"app_expires_at":"2030-01-01T00:00:00Z"},
                 "email_ownership_verified":false}
            """.trimIndent()
            Response.Builder().request(request).protocol(Protocol.HTTP_1_1)
                .code(if (path == "register") 201 else 200).message("OK")
                .body(response.toResponseBody()).build()
        }.build()
        val api = NetworkModule.authApi(NetworkModule.retrofit(fake))
        val address = "test@example.invalid"
        assertEquals(890, api.login(LoginRequest(address, " pass123")).body()!!.session.ttl)
        assertFalse(api.login(LoginRequest(address, " pass123", "fixture-v1")).body()!!.verified)
        val result = api.register(RegisterRequest(address, " pass123", "fixture", "abc", "A", "fixture-v1"))
        assertEquals(201, result.code())
        assertEquals(3, count)
    }
}
