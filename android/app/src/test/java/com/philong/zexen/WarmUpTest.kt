package com.philong.zexen

import com.philong.zexen.data.remote.api.*
import java.io.IOException
import kotlinx.coroutines.*
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.*
import org.junit.Test
import retrofit2.Response

class WarmUpTest {
    private var clock = 0L
    private var healthTime = 0L
    private var readyTime = 0L
    private var calls = 0
    private var status = 200
    private var ttl = 60
    private val waits = mutableListOf<Long>()
    private val retry = Retry({ clock }, { waits.add(it); clock += it }, { 5 })
    private val api = object : HealthApi {
        override suspend fun health(): Response<HealthResponse> {
            clock += healthTime
            calls++
            if (status == 0) throw IOException()
            if (status != 200) return Response.error(status, "".toResponseBody())
            return Response.success(HealthResponse("ok"))
        }
        override suspend fun ready(): Response<Ready> {
            clock += readyTime
            calls++
            return Response.success(Ready("ready", RuntimePolicy("unreviewed", false, false, ttl)))
        }
    }
    private val warm = WarmUp(api, retry)

    @Test fun closedPolicyAndLeaseFromStart() = runBlocking {
        readyTime = 59999
        assertEquals(200, warm.connect())
        assertFalse(warm.policy()!!.playback)
        assertFalse(warm.policy()!!.upload)
        clock++
        assertNull(warm.policy())
        readyTime = 60001
        assertEquals(200, warm.connect())
        assertNull(warm.policy())
        ttl = 61
        assertEquals(-1, warm.connect())
        assertNull(warm.policy())
    }

    @Test fun sharedBudget() = runBlocking {
        healthTime = 90000
        assertEquals(408, warm.connect())
        assertEquals(1, calls)
        healthTime = 85000
        readyTime = 5000
        assertEquals(408, warm.connect())
        assertNull(warm.policy())
        readyTime--
        assertEquals(200, warm.connect())
    }

    @Test fun boundedBackoffAndManualRetry() = runBlocking {
        status = 503
        healthTime = 89500
        assertEquals(503, warm.connect())
        assertTrue(waits.isEmpty())
        healthTime = 0
        status = 0
        assertEquals(0, warm.connect())
        assertEquals(listOf(1005L, 2005L, 4005L), waits)
        status = 429
        assertEquals(429, warm.connect())
        assertEquals(9, calls)
        status = 200
        assertEquals(200, warm.connect())
    }

    @Test fun cancellationStopsBackoff() = runBlocking {
        status = 503
        val job = launch(start = CoroutineStart.UNDISPATCHED) {
            WarmUp(api, Retry({ clock }, { awaitCancellation() })).connect()
        }
        job.cancelAndJoin()
        assertEquals(1, calls)
    }

    @Test fun realTimeoutCancelsTransport() = runBlocking {
        val real = Retry({ System.nanoTime() / 1000000 })
        var closed = false
        val result = real.execute<Unit>(Policy.Get, real.now() + 100) {
            try { awaitCancellation() } finally { closed = true }
        }
        assertTrue(closed)
        assertEquals(408, result.status)
    }

    @Test fun malformedOrCachedReadyNeverOpensPolicy() = runBlocking {
        var payload = ""
        val client = com.philong.zexen.di.NetworkModule.client().newBuilder().addInterceptor { chain ->
            val request = chain.request()
            val health = request.url.pathSegments.last() == "health"
            val body = if (health) """{"status":"ok"}""" else payload
            okhttp3.Response.Builder().request(request).protocol(okhttp3.Protocol.HTTP_1_1)
                .code(200).message("OK").header("Age", "1").body(body.toResponseBody()).build()
        }.build()
        val network = com.philong.zexen.di.NetworkModule
        val run = WarmUp(network.healthApi(network.retrofit(client)), retry)
        for (invalid in listOf("{}", """{"status":"ready"}""", "<html>",
            """{"status":"ready","runtime_policy":{"version":"unreviewed","upload_allowed":true,
                "playback_allowed":false,"lease_ttl_seconds":60}}""",
            """{"status":"ready","runtime_policy":{"version":"invalid","upload_allowed":true,
                "playback_allowed":true,"lease_ttl_seconds":60}}""")) {
            payload = invalid
            assertEquals(-1, run.connect())
            assertNull(run.policy())
        }
        payload = """{"status":"ready","runtime_policy":{"version":"unreviewed","upload_allowed":false,
            "playback_allowed":false,"lease_ttl_seconds":60}}"""
        assertEquals(200, run.connect())
        assertNull(run.policy())
    }
}
