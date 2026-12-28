package com.philong.zexen.data.session

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.AtomicFile
import dagger.hilt.android.qualifiers.ApplicationContext
import java.io.File
import java.security.KeyStore
import java.time.Instant
import java.util.UUID
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec
import javax.inject.Inject
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

@Serializable
class Binding(val user: String, val session: String, val refresh: String, val expires: String, val google: Boolean) {
    fun valid(now: Instant): Boolean = runCatching {
        val end = Instant.parse(expires)
        listOf(user, session).all { UUID.fromString(it).toString() == it && it != UUID(0, 0).toString() } &&
            refresh.isNotBlank() && refresh.length <= 8192 && end > now && end <= now.plusSeconds(604800)
    }.getOrDefault(false)
}

interface CredentialStore {
    fun load(): Binding?
    fun save(value: Binding)
    fun clear()
}

class KeystoreStore @Inject constructor(@ApplicationContext private val context: Context) : CredentialStore {
    private val file = EncryptedFile(context, "session")
    override fun load() = file.read()?.let { Json.decodeFromString<Binding>(it) }
    override fun save(value: Binding) = file.write(Json.encodeToString(value))
    override fun clear() {
        try {
            file.clear()
        } finally {
            com.philong.zexen.media.DraftStore(context).clear()
            val ranges = File(context.cacheDir, "video-ranges")
            if (ranges.exists()) check(ranges.deleteRecursively())
        }
    }
}

internal class EncryptedFile(context: Context, name: String) {
    private val file = AtomicFile(File(context.noBackupFilesDir, name))
    private val alias = "zexen.$name.v1"
    private fun keys() = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
    private fun key() = keys().getKey(alias, null) as SecretKey?
    private fun create(): SecretKey {
        val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
        generator.init(KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
            .setKeySize(256).setBlockModes(KeyProperties.BLOCK_MODE_GCM)
            .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build())
        return generator.generateKey()
    }

    fun read(): String? {
        val bytes = try {
            file.openRead().use {
                require(it.channel.size() in 29L..65536L)
                it.readBytes()
            }
        } catch (_: java.io.FileNotFoundException) {
            return null
        }
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.DECRYPT_MODE, requireNotNull(key()), GCMParameterSpec(128, bytes, 0, 12))
        return cipher.doFinal(bytes, 12, bytes.size - 12).decodeToString()
    }

    fun write(value: String) {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.ENCRYPT_MODE, key() ?: create())
        check(cipher.iv.size == 12)
        val bytes = cipher.iv + cipher.doFinal(value.encodeToByteArray())
        require(bytes.size <= 65536)
        val stream = file.startWrite()
        try {
            stream.write(bytes)
            stream.fd.sync()
            file.finishWrite(stream)
        } catch (failure: Exception) {
            file.failWrite(stream)
            throw failure
        }
        check(file.readFully().contentEquals(bytes))
    }

    fun clear() {
        try {
            file.delete()
            check(!file.baseFile.exists())
        } finally {
            keys().deleteEntry(alias)
        }
    }
}
