package com.philong.zexen.media

import android.content.Context
import android.graphics.Bitmap
import android.net.Uri
import android.os.Looper
import androidx.media3.common.MediaItem
import androidx.media3.common.MimeTypes
import androidx.media3.common.util.Clock
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.DataSourceBitmapLoader
import androidx.media3.effect.Presentation
import androidx.media3.exoplayer.mediacodec.MediaCodecSelector
import androidx.media3.transformer.Composition
import androidx.media3.transformer.DefaultAssetLoaderFactory
import androidx.media3.transformer.DefaultDecoderFactory
import androidx.media3.transformer.DefaultEncoderFactory
import androidx.media3.transformer.EditedMediaItem
import androidx.media3.transformer.Effects
import androidx.media3.transformer.ExportException
import androidx.media3.transformer.ExportResult
import androidx.media3.transformer.InAppMp4Muxer
import androidx.media3.transformer.ProgressHolder
import androidx.media3.transformer.TransformationRequest
import androidx.media3.transformer.Transformer
import androidx.media3.transformer.VideoEncoderSettings
import java.io.File
import java.util.UUID
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext

internal data class PreparedVideo(
    val key: UUID, val video: Binary, val cover: Binary, val image: Bitmap,
    val info: VideoInfo, val moovEnd: Long, val fallback: Boolean
)

internal suspend fun prepareVideo(
    context: Context, uri: Uri, directory: File, progress: (Int?, Bitmap?) -> Unit
): PreparedVideo = withContext(Dispatchers.IO) {
    val input = File(directory, "source")
    val output = File(directory, "video.mp4")
    val jpeg = File(directory, "cover.jpg")
    var stage = Problem.READ
    try {
        verify(directory.mkdir(), Problem.SPACE)
        copySource(context.contentResolver, uri, input)
        ensureActive()
        stage = Problem.UNSUPPORTED
        val source = inspect(input)
        stage = Problem.EXPORT
        val preview = previewFrame(input, source.size)
        val fallback = transcode(context, input, output, source.size.fitted()) { percent ->
            progress(percent, preview)
        }
        input.delete()
        ensureActive()
        val info = inspect(output, source)
        val end = moovEnd(output)
        stage = Problem.COVER
        val image = thumbnail(output, info, jpeg)
        ensureActive()
        PreparedVideo(UUID.randomUUID(), seal(output, VIDEO_LIMIT), seal(jpeg, COVER_LIMIT),
            image, info, end, fallback)
    } catch (error: Exception) {
        ensureActive()
        if (error is MediaFailure) throw error
        throw MediaFailure(if (error.outOfSpace() || directory.usableSpace < COVER_LIMIT) Problem.SPACE else stage)
    }
}

@androidx.annotation.OptIn(UnstableApi::class)
private suspend fun transcode(
    context: Context, input: File, output: File, size: Size, progress: (Int?) -> Unit
): Boolean = withContext(Dispatchers.Main.immediate) {
    progress(null)
    val done = CompletableDeferred<Unit>()
    var fallback = false
    val listener = object : Transformer.Listener {
        override fun onCompleted(composition: Composition, exportResult: ExportResult) {
            done.complete(Unit)
        }

        override fun onError(composition: Composition, exportResult: ExportResult, exportException: ExportException) {
            done.completeExceptionally(exportException)
        }

        override fun onFallbackApplied(
            composition: Composition, originalTransformationRequest: TransformationRequest,
            fallbackTransformationRequest: TransformationRequest
        ) {
            fallback = true
        }
    }
    val scale = Presentation.createForWidthAndHeight(size.width, size.height, Presentation.LAYOUT_SCALE_TO_FIT)
    val item = EditedMediaItem.Builder(MediaItem.fromUri(Uri.fromFile(input)))
        .setEffects(Effects(emptyList(), listOf(scale))).build()
    val encoder = DefaultEncoderFactory.Builder(context)
        .setRequestedVideoEncoderSettings(VideoEncoderSettings.Builder().setBitrate(2_000_000).build()).build()
    val decoder = DefaultDecoderFactory.Builder(context)
        .setMediaCodecSelector { mime, secure, tunneling ->
            // Goldfish có thể bỏ khung hình đầu ngay cả khi thời lượng xuất vẫn đúng.
            val codecs = MediaCodecSelector.DEFAULT.getDecoderInfos(mime, secure, tunneling)
            if (MimeTypes.isVideo(mime)) codecs.sortedBy { it.name.startsWith("OMX.android.goldfish.") }
            else codecs
        }.build()
    val loader = DefaultAssetLoaderFactory(
        context, decoder, Clock.DEFAULT, null, DataSourceBitmapLoader.Builder(context).build()
    )
    val transformer = Transformer.Builder(context)
        .setLooper(Looper.getMainLooper())
        .setAssetLoaderFactory(loader)
        .setEncoderFactory(encoder)
        .setVideoMimeType(MimeTypes.VIDEO_H264)
        .setAudioMimeType(MimeTypes.AUDIO_AAC)
        .setMuxerFactory(InAppMp4Muxer.Factory())
        .addListener(listener)
        .build()
    try {
        transformer.start(item, output.absolutePath)
        val holder = ProgressHolder()
        while (!done.isCompleted) {
            val available = transformer.getProgress(holder) == Transformer.PROGRESS_STATE_AVAILABLE
            progress(holder.progress.takeIf { available && it in 0..99 })
            delay(200)
        }
        done.await()
        fallback
    } finally {
        transformer.removeListener(listener)
        if (!done.isCompleted) transformer.cancel()
    }
}
