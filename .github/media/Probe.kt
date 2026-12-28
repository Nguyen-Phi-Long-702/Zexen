package com.philong.zexen.media

import android.content.Context
import android.net.Uri
import android.util.Log
import androidx.core.content.FileProvider
import java.io.File
import java.io.RandomAccessFile
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal object Probe {
    var mode = "picker"
    fun record(message: String) {
        Log.i("VideoBoundary", "$mode $message")
    }

    fun initialize(context: Context) {
        mode = File(context.filesDir, "mode").takeIf { it.exists() }?.readText()?.trim() ?: "picker"
        record("start")
    }

    private fun pad(file: File, bytes: Long) {
        RandomAccessFile(file, "rw").use {
            val length = it.length()
            val extra = bytes - length
            require(extra in 8..Int.MAX_VALUE.toLong())
            it.seek(length)
            it.writeInt(extra.toInt())
            it.writeBytes("free")
            it.setLength(bytes)
            record("original=$length padded=${it.length()}")
        }
    }

    suspend fun fixture(context: Context): Uri? = withContext(Dispatchers.IO) {
        if (mode == "picker" || mode == "document") return@withContext null
        if (mode == "lost") {
            val saved = File(context.filesDir, "selection")
            if (!saved.exists()) return@withContext null
            val uri = Uri.parse(saved.readText())
            record("grant=${context.checkUriPermission(uri, android.os.Process.myPid(), android.os.Process.myUid(), 1)}")
            return@withContext uri
        }
        val file = File(context.filesDir, "data/source.mp4")
        file.parentFile!!.mkdirs()
        if (mode == "control" || mode == "software") {
            return@withContext FileProvider.getUriForFile(context, "com.philong.zexen.boundary.files",
                File(file.parentFile, "repeat.mp4"))
        }
        val asset = when(mode) {
            "decoder" -> "large.mp4"
            "av1" -> "av1.mp4"
            "noise", "coverOnly" -> "noise.mp4"
            else -> "base.mp4"
        }
        context.assets.open(asset).use { input -> file.outputStream().use { input.copyTo(it) } }
        when (mode) {
            "source100" -> pad(file, 104857600L)
            "sourceOver", "pipeOver" -> pad(file, 104857601L)
        }
        FileProvider.getUriForFile(context, "com.philong.zexen.boundary.files", file)
    }

    fun output(file: File) {
        when (mode) {
            "video50" -> pad(file, 52428800L)
            "videoOver" -> pad(file, 52428801L)
        }
    }

    fun count(file: File, output: Boolean) {
        val extractor = android.media.MediaExtractor()
        try {
            extractor.setDataSource(file.absolutePath)
            extractor.selectTrack((0 until extractor.trackCount).single {
                extractor.getTrackFormat(it).getString(android.media.MediaFormat.KEY_MIME)?.startsWith("video/") == true
            })
            var samples = 0
            var last = -1L
            while (extractor.sampleTime >= 0) {
                samples++
                last = maxOf(last, extractor.sampleTime)
                if (!extractor.advance()) break
            }
            record("output=$output frames=$samples lastUs=$last")
        } finally {
            extractor.release()
        }
    }

    fun limited(context: Context): java.io.OutputStream {
        val thread = android.os.HandlerThread("sample-volume").apply { start() }
        val callback = object : android.os.ProxyFileDescriptorCallback() {
            override fun onGetSize() = 0L
            override fun onWrite(offset: Long, size: Int, data: ByteArray): Int {
                record("write=$size limit=ENOSPC")
                mode = "retry"
                throw android.system.ErrnoException("write", android.system.OsConstants.ENOSPC)
            }
            override fun onRelease() { thread.quitSafely() }
        }
        val fd = context.getSystemService(android.os.storage.StorageManager::class.java)!!
            .openProxyFileDescriptor(android.os.ParcelFileDescriptor.MODE_WRITE_ONLY, callback,
                android.os.Handler(thread.looper))
        return android.os.ParcelFileDescriptor.AutoCloseOutputStream(fd)
    }

    @androidx.annotation.OptIn(androidx.media3.common.util.UnstableApi::class)
    fun muxer(context: Context): androidx.media3.muxer.Muxer.Factory {
        val normal = androidx.media3.transformer.InAppMp4Muxer.Factory()
        if (mode != "proxyExport") return normal
        return object : androidx.media3.muxer.Muxer.Factory by normal {
            override fun create(path: String): androidx.media3.muxer.Muxer {
                val delegate = normal.create(path)
                return object : androidx.media3.muxer.Muxer by delegate {
                    private var samples = 0
                    override fun writeSampleData(trackId: Int, byteBuffer: java.nio.ByteBuffer,
                        bufferInfo: androidx.media3.muxer.BufferInfo) {
                        if (++samples == 4) {
                            try {
                                val bytes = ByteArray(byteBuffer.remaining())
                                byteBuffer.duplicate().get(bytes)
                                limited(context).use { it.write(bytes) }
                            } catch (e: java.io.IOException) {
                                throw androidx.media3.muxer.MuxerException("sample write", e)
                            }
                        }
                        delegate.writeSampleData(trackId, byteBuffer, bufferInfo)
                    }
                }
            }
        }
    }

    fun trace(error: Exception) {
        val types = generateSequence<Throwable>(error) { it.cause }.take(12).map {
            if (it is android.system.ErrnoException) "errno=${it.errno}" else it.javaClass.simpleName
        }
        record("causes=${types.joinToString(",")} full=${error.outOfSpace()}")
    }
}

class SampleProvider : FileProvider() {
    override fun openFile(uri: Uri, mode: String): android.os.ParcelFileDescriptor {
        if (Probe.mode != "pipe" && Probe.mode != "pipeOver") return requireNotNull(super.openFile(uri, mode))
        val pipe = android.os.ParcelFileDescriptor.createPipe()
        val original = requireNotNull(super.openFile(uri, "r"))
        kotlin.concurrent.thread {
            try {
                android.os.ParcelFileDescriptor.AutoCloseInputStream(original).use { input ->
                    android.os.ParcelFileDescriptor.AutoCloseOutputStream(pipe[1]).use { output ->
                        input.copyTo(output)
                    }
                }
            } catch (_: java.io.IOException) {
                Probe.record("pipe closed")
            }
        }
        return pipe[0]
    }
}
