package com.philong.zexen.media

import java.io.File
import java.io.RandomAccessFile
import java.security.MessageDigest
import kotlin.math.abs

internal const val SOURCE_LIMIT = 100L * 1024 * 1024
internal const val VIDEO_LIMIT = 50L * 1024 * 1024
internal const val COVER_LIMIT = 512L * 1024
internal const val MAX_DURATION_US = 60_000_000L

internal enum class Problem {
    READ, LIMIT, UNSUPPORTED, COLOR, SPACE, OUTPUT_SIZE, EXPORT, COVER
}

internal class MediaFailure(val problem: Problem) : Exception()

internal fun verify(ok: Boolean, problem: Problem = Problem.UNSUPPORTED) {
    if (!ok) throw MediaFailure(problem)
}

internal data class Size(val width: Int, val height: Int) {
    fun fitted(): Size {
        verify(width >= 2 && height >= 2)
        val scale = minOf(1.0, 720.0 / minOf(width, height), 1280.0 / maxOf(width, height))
        return Size((width * scale).toInt() / 2 * 2, (height * scale).toInt() / 2 * 2)
            .also { verify(it.width > 0 && it.height > 0) }
    }

    fun fits(source: Size): Boolean {
        if (width !in 1..minOf(source.width, 1280) || height !in 1..minOf(source.height, 1280) ||
            minOf(width, height) > 720) return false
        val difference = abs(width.toLong() * source.height - height.toLong() * source.width)
        return difference <= 2L * maxOf(source.width, source.height)
    }
}

internal fun verifyLength(bytes: Long, durationUs: Long, output: Boolean) {
    val limit = if (output) VIDEO_LIMIT else SOURCE_LIMIT
    verify(bytes > 0 && durationUs > 0, if (output) Problem.EXPORT else Problem.READ)
    verify(bytes <= limit, if (output) Problem.OUTPUT_SIZE else Problem.LIMIT)
    verify(durationUs <= MAX_DURATION_US, if (output) Problem.EXPORT else Problem.LIMIT)
}

internal data class Binary(val file: File, val bytes: Long, val sha256: String)

internal fun seal(file: File, cap: Long): Binary {
    verify(file.setReadOnly(), Problem.EXPORT)
    val digest = MessageDigest.getInstance("SHA-256")
    var count = 0L
    file.inputStream().buffered().use { input ->
        val buffer = ByteArray(65536)
        while (true) {
            val n = input.read(buffer)
            if (n < 0) break
            count += n
            verify(count <= cap, Problem.EXPORT)
            digest.update(buffer, 0, n)
        }
    }
    verify(count > 0 && count == file.length(), Problem.EXPORT)
    return Binary(file, count, digest.digest().joinToString("") { "%02x".format(it) })
}

internal fun moovEnd(file: File): Long = RandomAccessFile(file, "r").use { input ->
    val end = minOf(input.length(), 1024L * 1024)
    var moov = 0L
    var offset = 0L
    while (offset <= end - 8) {
        input.seek(offset)
        val size = input.readInt().toLong() and 0xffffffffL
        val type = input.readInt()
        val header = if (size == 1L) 16 else 8
        verify(end - offset >= header, Problem.EXPORT)
        val length = when (size) {
            0L -> input.length() - offset
            1L -> input.readLong()
            else -> size
        }
        verify(length >= header && length <= input.length() - offset, Problem.EXPORT)
        if (type == 0x6d646174) { // mdat
            verify(moov > 0 && length > header, Problem.EXPORT)
            return@use moov
        }
        offset += length
        if (type == 0x6d6f6f76) { // moov
            verify(moov == 0L && length > header && offset <= end, Problem.EXPORT)
            moov = offset
        }
    }
    throw MediaFailure(Problem.EXPORT)
}
