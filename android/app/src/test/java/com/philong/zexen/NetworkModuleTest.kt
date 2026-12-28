package com.philong.zexen

import com.philong.zexen.di.NetworkModule
import kotlinx.coroutines.runBlocking
import okhttp3.Protocol
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Test

class NetworkModuleTest {
    @Test
    fun healthUsesVersionedHttpsPathAndDecodesStatus() = runBlocking {
        val client = NetworkModule.client()
        assertFalse(client.followRedirects)
        assertFalse(client.retryOnConnectionFailure)
        val fake = client.newBuilder().addInterceptor { chain ->
            val request = chain.request()
            assertEquals("GET", request.method)
            assertEquals("https://zexen.onrender.com/api/v1/health", request.url.toString())
            Response.Builder()
                .request(request)
                .protocol(Protocol.HTTP_1_1)
                .code(200)
                .message("OK")
                .body("""{"status":"ok"}""".toResponseBody())
                .build()
        }.build()
        val api = NetworkModule.healthApi(NetworkModule.retrofit(fake))
        assertEquals("ok", api.health().body()!!.status)
    }
}
