package com.philong.zexen

import android.content.pm.ApplicationInfo
import androidx.test.platform.app.InstrumentationRegistry
import com.philong.zexen.data.session.Binding
import com.philong.zexen.data.session.KeystoreStore
import java.io.File
import java.security.KeyStore
import java.time.Instant
import java.util.UUID
import org.junit.Assert.*
import org.junit.Test

class KeystoreTest {
    private val context = InstrumentationRegistry.getInstrumentation().targetContext
    private val file = File(context.noBackupFilesDir, "session")
    private val store = KeystoreStore(context)
    private val value = Binding(UUID.randomUUID().toString(), UUID.randomUUID().toString(),
        UUID.randomUUID().toString(), Instant.now().plusSeconds(3600).toString(), false)

    @Test fun encryptedRoundTrip() {
        assertTrue(context.packageName.endsWith(".sandbox"))
        assertEquals(0, context.applicationInfo.flags and ApplicationInfo.FLAG_ALLOW_BACKUP)
        try {
            store.save(value)
            val first = file.readBytes()
            assertFalse(first.decodeToString().contains(value.refresh))
            store.save(value)
            assertFalse(first.take(12) == file.readBytes().take(12))
            assertTrue(KeystoreStore(context).load()?.refresh == value.refresh)
            val keys = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
            assertNull(keys.getKey("zexen.session.v1", null).encoded)
            for (index in listOf(0, 12, first.lastIndex)) {
                file.writeBytes(first.clone().apply { this[index] = (this[index].toInt() xor 1).toByte() })
                assertTrue(runCatching { store.load() }.isFailure)
            }
            file.writeBytes(first)
            keys.deleteEntry("zexen.session.v1")
            assertTrue(runCatching { store.load() }.isFailure)
            file.writeBytes(byteArrayOf(0))
            assertTrue(runCatching { store.load() }.isFailure)
        } finally {
            store.clear()
        }
        assertNull(store.load())
    }
}
