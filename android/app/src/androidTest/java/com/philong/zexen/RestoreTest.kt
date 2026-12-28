package com.philong.zexen

import androidx.test.platform.app.InstrumentationRegistry
import com.philong.zexen.data.remote.api.*
import com.philong.zexen.data.session.*
import com.philong.zexen.di.NetworkModule
import java.io.File
import java.time.Instant
import java.util.UUID
import kotlinx.coroutines.*
import okhttp3.Protocol
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.*
import org.junit.Test

class RestoreTest {
    @Test fun acrossProcesses() = runBlocking {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        check(context.packageName.endsWith(".sandbox"))
        val store = KeystoreStore(context)
        val phase = InstrumentationRegistry.getArguments().getString("phase")
        org.junit.Assume.assumeTrue(phase == "seed" || phase == "restore")
        val seed = phase == "seed"
        val original = if (seed) null else store.load()
        val id = original?.user ?: UUID.randomUUID().toString()
        val sid = original?.session ?: UUID.randomUUID().toString()
        val end = original?.expires ?: Instant.now().plusSeconds(3600).toString()
        val access = UUID.randomUUID().toString()
        val refresh = UUID.randomUUID().toString()
        val client = NetworkModule.client().newBuilder().addInterceptor { chain ->
            val request = chain.request()
            val route = request.url.pathSegments.last()
            if (route == "logout") throw java.net.SocketTimeoutException()
            check(route == if (seed) "login" else "refresh")
            val payload = """{"user":{"id":"$id","username":"abc","display_name":"A","avatar_url":null},
                "session":{"access_token":"$access","refresh_token":"$refresh","session_id":"$sid",
                "expires_in":120,"app_expires_at":"$end"}}"""
            Response.Builder().request(request).protocol(Protocol.HTTP_1_1).code(200)
                .message("ok").body(payload.toResponseBody()).build()
        }.build()
        val api = NetworkModule.authApi(NetworkModule.retrofit(client))
        val manager = SessionManager(api, store)
        val file = File(context.noBackupFilesDir, "session")
        if (seed) {
            manager.login(0, false, false) { api.login(LoginRequest("a", "b")) }
            assertTrue(manager.signedIn.value?.owner?.userId == id)
            val bytes = file.readBytes().decodeToString()
            assertFalse(bytes.contains(access) || bytes.contains(refresh) || bytes.contains(id))
        } else {
            assertNotNull(original)
            assertNull(manager.signedIn.value)
            assertTrue(manager.restore())
            assertTrue(manager.signedIn.value?.owner?.userId == id)
            assertTrue(store.load()?.refresh == refresh)
            file.writeBytes(file.readBytes().apply { this[lastIndex] = (last().toInt() xor 1).toByte() })
            val cold = SessionManager(api, store)
            assertTrue(cold.restore())
            assertNull(cold.signedIn.value)
            assertFalse(file.exists())

            val owner = requireNotNull(manager.signedIn.value).owner
            val generation = manager.nextMedia(owner)
            val draft = File(context.cacheDir, "export-" + UUID.randomUUID())
            val picked = File(context.cacheDir, "library-" + UUID.randomUUID())
            try {
                check(picked.createNewFile())
                check(draft.mkdir())
                var applied = false
                val export = launch(start = CoroutineStart.UNDISPATCHED) {
                    try {
                        picked.copyTo(File(draft, "source"))
                        awaitCancellation()
                    } finally {
                        manager.applyIfCurrent(owner) { applied = true }
                        draft.deleteRecursively()
                    }
                }
                manager.track(owner, export)
                assertEquals(Logout.Unknown, manager.logout(owner.generation))
                assertTrue(export.isCancelled && export.isCompleted)
                assertTrue(generation != manager.mediaGeneration)
                assertTrue(picked.exists())
                assertFalse(draft.exists() || applied)
            } finally {
                draft.deleteRecursively()
                picked.delete()
            }
        }
    }
}
