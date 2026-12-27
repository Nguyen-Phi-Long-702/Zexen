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
        val asset = when(mode) {
            "decoder" -> "large.mp4"
            "av1" -> "av1.mp4"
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

    fun trace(error: Exception) {
        val types = generateSequence<Throwable>(error) { it.cause }.take(12).map {
            if (it is android.system.ErrnoException) "errno=${it.errno}" else it.javaClass.simpleName
        }
        record("causes=${types.joinToString(",")} full=${error.outOfSpace()}")
    }
}

class SampleProvider : FileProvider() {
    override fun openFile(uri: Uri, mode: String): android.os.ParcelFileDescriptor {
        if (Probe.mode != "pipe" && Probe.mode != "pipeOver") return super.openFile(uri, mode)
        val pipe = android.os.ParcelFileDescriptor.createPipe()
        val original = super.openFile(uri, "r")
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
