package com.philong.zexen.media

import android.content.ContentResolver
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.media.MediaCodecList
import android.media.MediaExtractor
import android.media.MediaFormat
import android.media.MediaMetadataRetriever
import android.net.Uri
import android.os.Build
import android.system.ErrnoException
import android.system.OsConstants
import java.io.ByteArrayOutputStream
import java.io.File
import java.io.RandomAccessFile
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive

internal data class VideoInfo(
    val size: Size, val rotation: Int, val durationUs: Long, val codec: String, val audio: String?
)

internal fun Throwable.outOfSpace(): Boolean = generateSequence(this) { it.cause }.any {
    (it is ErrnoException && it.errno == OsConstants.ENOSPC) ||
        it.message.orEmpty().contains("ENOSPC") || it.message.orEmpty().contains("No space left")
}

internal suspend fun copySource(resolver: ContentResolver, uri: Uri, target: File) {
    verify(uri.scheme == ContentResolver.SCHEME_CONTENT, Problem.READ)
    val descriptor = resolver.openAssetFileDescriptor(uri, "r") ?: throw MediaFailure(Problem.READ)
    descriptor.use {
        val declared = it.length
        verify(declared <= SOURCE_LIMIT, Problem.LIMIT)
        val reserve = VIDEO_LIMIT + COVER_LIMIT
        verify(target.parentFile!!.usableSpace >= reserve + declared.coerceAtLeast(0), Problem.SPACE)
        it.createInputStream().use { input ->
            target.outputStream().buffered().use { output ->
                val buffer = ByteArray(65536)
                var total = 0L
                while (true) {
                    currentCoroutineContext().ensureActive()
                    val count = input.read(buffer)
                    if (count < 0) break
                    total += count
                    verify(total <= SOURCE_LIMIT, Problem.LIMIT)
                    output.write(buffer, 0, count)
                }
                verify(total > 0 && (declared < 0 || total == declared), Problem.READ)
            }
        }
        verify(target.usableSpace >= reserve, Problem.SPACE)
    }
}

private fun isMp4(file: File): Boolean = RandomAccessFile(file, "r").use { input ->
    val bytes = ByteArray(minOf(4096L, input.length()).toInt())
    input.readFully(bytes)
    val header = String(bytes, Charsets.ISO_8859_1)
    if (header.startsWith("ftyp", 4)) {
        verify(header.length >= 12 && header.substring(8, 12) in setOf(
            "isom", "iso2", "iso4", "iso5", "iso6", "mp41", "mp42", "avc1", "M4V ", "MSNV"
        ))
        true
    } else {
        verify(header.startsWith("\u001a\u0045\u00df\u00a3") &&
            header.contains("\u0042\u0082\u0084webm"))
        false
    }
}

private fun MediaFormat.intOrNull(key: String) = if (containsKey(key)) getInteger(key) else null

internal fun inspect(file: File, source: VideoInfo? = null): VideoInfo {
    val output = source != null
    verifyLength(file.length(), 1, output)
    verify(isMp4(file) || !output, Problem.EXPORT)
    val extractor = MediaExtractor()
    try {
        extractor.setDataSource(file.absolutePath)
        val tracks = (0 until extractor.trackCount).map(extractor::getTrackFormat)
        val video = tracks.singleOrNull { it.getString(MediaFormat.KEY_MIME)?.startsWith("video/") == true }
            ?: throw MediaFailure(Problem.UNSUPPORTED)
        val sound = tracks.filter { it.getString(MediaFormat.KEY_MIME)?.startsWith("audio/") == true }
        verify(sound.size <= 1)
        val audio = sound.firstOrNull()?.getString(MediaFormat.KEY_MIME)
        val codec = video.getString(MediaFormat.KEY_MIME) ?: throw MediaFailure(Problem.UNSUPPORTED)
        verify(codec != MediaFormat.MIMETYPE_VIDEO_DOLBY_VISION &&
            video.intOrNull(MediaFormat.KEY_COLOR_TRANSFER) == MediaFormat.COLOR_TRANSFER_SDR_VIDEO &&
            !video.containsKey(MediaFormat.KEY_HDR_STATIC_INFO), Problem.COLOR)
        val width = video.getInteger(MediaFormat.KEY_WIDTH)
        val height = video.getInteger(MediaFormat.KEY_HEIGHT)
        val rotation = video.intOrNull(MediaFormat.KEY_ROTATION) ?: 0
        verify(rotation in listOf(0, 90, 180, 270))
        val size = if (rotation == 90 || rotation == 270) Size(height, width) else Size(width, height)
        val duration = video.getLong(MediaFormat.KEY_DURATION)
        verifyLength(file.length(), duration, output)
        sound.forEach { verifyLength(file.length(), it.getLong(MediaFormat.KEY_DURATION), output) }
        if (source == null) {
            val codecs = MediaCodecList(MediaCodecList.REGULAR_CODECS)
            verify(codecs.findDecoderForFormat(video) != null)
            sound.forEach { verify(codecs.findDecoderForFormat(it) != null) }
        } else {
            verify(codec == MediaFormat.MIMETYPE_VIDEO_AVC && size.fits(source.size), Problem.EXPORT)
            verify(audio == if (source.audio == null) null else MediaFormat.MIMETYPE_AUDIO_AAC, Problem.EXPORT)
        }
        return VideoInfo(size, rotation, duration, codec, audio)
    } finally {
        extractor.release()
    }
}

internal fun previewFrame(input: File, size: Size): Bitmap? {
    val retriever = MediaMetadataRetriever()
    return try {
        retriever.setDataSource(input.absolutePath)
        if (Build.VERSION.SDK_INT >= 27) {
            retriever.getScaledFrameAtTime(0, MediaMetadataRetriever.OPTION_CLOSEST_SYNC, 540, 960)
        } else if (size.width.toLong() * size.height <= 1280 * 720) {
            retriever.getFrameAtTime(0, MediaMetadataRetriever.OPTION_CLOSEST_SYNC)
        } else null
    } catch (_: RuntimeException) {
        null
    } finally {
        retriever.release()
    }
}

internal fun thumbnail(video: File, info: VideoInfo, jpeg: File): Bitmap {
    verify(video.usableSpace >= COVER_LIMIT, Problem.SPACE)
    val retriever = MediaMetadataRetriever()
    val frame = try {
        retriever.setDataSource(video.absolutePath)
        retriever.getFrameAtTime(minOf(1_000_000L, info.durationUs / 2), MediaMetadataRetriever.OPTION_CLOSEST)
            ?: throw MediaFailure(Problem.COVER)
    } finally {
        retriever.release()
    }
    try {
        val size = Size(frame.width, frame.height).fitted()
        verify(size.fits(info.size), Problem.COVER)
        val scaled = Bitmap.createScaledBitmap(frame, size.width, size.height, true)
        try {
            val bytes = ByteArrayOutputStream()
            for (quality in 92 downTo 32 step 10) {
                bytes.reset()
                verify(scaled.compress(Bitmap.CompressFormat.JPEG, quality, bytes), Problem.COVER)
                if (bytes.size() in 1..COVER_LIMIT.toInt()) {
                    jpeg.outputStream().use { bytes.writeTo(it) }
                    return BitmapFactory.decodeFile(jpeg.absolutePath) ?: throw MediaFailure(Problem.COVER)
                }
            }
            throw MediaFailure(Problem.COVER)
        } finally {
            if (scaled !== frame) scaled.recycle()
        }
    } finally {
        frame.recycle()
    }
}
