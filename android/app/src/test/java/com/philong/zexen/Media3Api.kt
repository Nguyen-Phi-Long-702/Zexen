package com.philong.zexen

import android.content.Context
import androidx.media3.common.MimeTypes
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.source.preload.DefaultPreloadManager
import androidx.media3.transformer.InAppMp4Muxer
import androidx.media3.transformer.Transformer

// Chỉ biên dịch API. Codec và vòng đời player phải kiểm trên điện thoại.
@UnstableApi
internal fun checkMediaFactories(context: Context) {
    Transformer.Builder(context)
        .setVideoMimeType(MimeTypes.VIDEO_H264)
        .setAudioMimeType(MimeTypes.AUDIO_AAC)
        .setMuxerFactory(InAppMp4Muxer.Factory())
        .build()

    val builder = DefaultPreloadManager.Builder(context) {
        DefaultPreloadManager.PreloadStatus.PRELOAD_STATUS_NOT_PRELOADED
    }
    val manager = builder.build()
    builder.buildExoPlayer().release()
    manager.release()
}
