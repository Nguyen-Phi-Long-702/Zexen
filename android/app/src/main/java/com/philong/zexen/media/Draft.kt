package com.philong.zexen.media

import android.content.Context
import android.content.Intent
import android.net.Uri
import com.philong.zexen.data.session.EncryptedFile
import com.philong.zexen.data.session.Owner
import java.io.ByteArrayOutputStream
import java.io.DataOutputStream
import java.io.File
import java.security.MessageDigest
import java.text.Normalizer
import java.util.UUID
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

internal fun normalizePost(value: String) = Normalizer.normalize(value, Normalizer.Form.NFC)

internal fun parseTags(input: String): List<String>? {
    if (input.isBlank()) return emptyList()
    val tags = normalizePost(input).trim().split(Regex("\\s+")).map { it.removePrefix("#") }
    return tags.takeIf { it.size <= 10 && it.all { tag -> tag.matches(Regex("[\\p{L}\\p{N}_]{1,30}")) } }
}

@Serializable
internal data class Draft(
    val owner: String, val generation: Long, val session: String, val id: String,
    val uri: String, val persisted: Boolean, val caption: String, val tags: List<String>,
    val bytes: Long, val digest: String, val coverBytes: Long, val coverDigest: String,
    val fingerprint: String = "", val submitted: Boolean = false, val cancel: Boolean = false
) {
    fun hash(): String {
        val out = ByteArrayOutputStream()
        DataOutputStream(out).use { data ->
            fun field(s: String) {
                val raw = s.encodeToByteArray()
                data.writeInt(raw.size)
                data.write(raw)
            }
            field("upload-fingerprint-v1")
            field("VIDEO")
            field(caption)
            data.writeInt(tags.size)
            tags.forEach(::field)
            data.writeLong(bytes)
            field(digest)
            data.writeLong(coverBytes)
            field(coverDigest)
        }
        return MessageDigest.getInstance("SHA-256").digest(out.toByteArray()).joinToString("") { "%02x".format(it) }
    }
}

internal class DraftStore(private val context: Context) {
    private val blob = EncryptedFile(context, "draft")
    private val dir = File(context.cacheDir, "posting")
    val video get() = File(dir, "video.mp4")
    val cover get() = File(dir, "cover.jpg")

    fun read(): Draft? = blob.read()?.let { Json.decodeFromString<Draft>(it) }

    fun save(d: Draft) {
        require(d.hash() == d.fingerprint && UUID.fromString(d.id).toString() == d.id)
        blob.write(Json.encodeToString(d))
    }

    fun prepare(owner: Owner, session: String, result: PreparedVideo, source: Uri, caption: String, tags: List<String>): Draft {
        check(read() == null)
        if (dir.exists()) check(dir.deleteRecursively())
        check(dir.mkdir())
        val resolver = context.contentResolver
        val persisted = runCatching {
            resolver.takePersistableUriPermission(source, Intent.FLAG_GRANT_READ_URI_PERMISSION)
        }.isSuccess
        try {
            check(result.video.file.renameTo(video) && result.cover.file.renameTo(cover))
            val d = Draft(owner.userId, owner.generation, session, result.key.toString(), source.toString(), persisted,
                normalizePost(caption), tags, result.video.bytes, result.video.sha256, result.cover.bytes, result.cover.sha256)
            return d.copy(fingerprint = d.hash()).also(::save)
        } catch (e: Exception) {
            dir.deleteRecursively()
            if (persisted) runCatching { resolver.releasePersistableUriPermission(source, Intent.FLAG_GRANT_READ_URI_PERMISSION) }
            throw e
        }
    }

    fun valid(d: Draft): Boolean = runCatching {
        val resolver = context.contentResolver
        if (d.persisted) require(resolver.persistedUriPermissions.any { it.uri.toString() == d.uri && it.isReadPermission })
        requireNotNull(resolver.openAssetFileDescriptor(Uri.parse(d.uri), "r")).close()
        d.hash() == d.fingerprint && video.length() == d.bytes && cover.length() == d.coverBytes &&
            seal(video, VIDEO_LIMIT).sha256 == d.digest && seal(cover, COVER_LIMIT).sha256 == d.coverDigest
    }.getOrDefault(false)

    fun clear() {
        val d = runCatching { read() }.getOrNull()
        if (d?.persisted == true) runCatching {
            context.contentResolver.releasePersistableUriPermission(Uri.parse(d.uri), Intent.FLAG_GRANT_READ_URI_PERMISSION)
        }
        blob.clear()
        if (dir.exists()) check(dir.deleteRecursively())
    }
}
