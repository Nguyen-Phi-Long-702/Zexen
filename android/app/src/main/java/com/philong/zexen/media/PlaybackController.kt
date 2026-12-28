package com.philong.zexen.media

import android.content.Context
import android.os.Looper
import android.view.SurfaceView
import androidx.media3.common.AudioAttributes
import androidx.media3.common.MediaItem
import androidx.media3.common.Player
import androidx.media3.common.PlaybackException
import androidx.media3.common.util.UnstableApi
import androidx.media3.database.StandaloneDatabaseProvider
import androidx.media3.datasource.DataSource
import androidx.media3.datasource.DataSpec
import androidx.media3.datasource.BaseDataSource
import androidx.media3.common.C
import okhttp3.Request
import okhttp3.OkHttpClient
import okhttp3.Response
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import androidx.media3.datasource.cache.CacheDataSource
import androidx.media3.datasource.cache.LeastRecentlyUsedCacheEvictor
import androidx.media3.datasource.cache.SimpleCache
import androidx.media3.exoplayer.DefaultLoadControl
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.source.ProgressiveMediaSource
import com.philong.zexen.data.remote.api.WarmUp
import com.philong.zexen.data.session.SessionManager
import java.io.File
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

internal fun assetVersion(url: String): String? {
    val address = url.toHttpUrlOrNull() ?: return null
    if (!address.isHttps || address.host != "res.cloudinary.com" || address.port != 443 ||
        address.username.isNotEmpty() || address.password.isNotEmpty() || address.query != null ||
        address.fragment != null || address.toString() != url) return null
    val path = address.pathSegments
    if (path.size < 6 || path[0].isEmpty() || path[1] != "video" || path[2] != "upload" ||
        path[3] != "fl_original" || !path[4].matches(Regex("v[1-9][0-9]*")) ||
        !path.last().endsWith(".mp4")) return null
    return address.encodedPath
}

@UnstableApi
private class LeasedSource(
    private val client: OkHttpClient,
    private val allowed: () -> Boolean,
    private val url: String
) : BaseDataSource(true) {
    private var response: Response? = null
    private var remaining = 0L
    private var opened = false

    override fun getUri() = response?.let { android.net.Uri.parse(url) }

    override fun open(dataSpec: DataSpec): Long {
        if (!allowed() || dataSpec.uri.toString() != url) throw IOException("Playback paused")
        transferInitializing(dataSpec)
        val start = dataSpec.position
        val end = if (dataSpec.length == C.LENGTH_UNSET.toLong()) "" else (start + dataSpec.length - 1).toString()
        val request = Request.Builder().url(url).header("Range", "bytes=$start-$end")
            .header("Accept-Encoding", "identity").build()
        val result = client.newCall(request).execute()
        if (result.code != 206 || result.header("Content-Range")?.startsWith("bytes $start-") != true ||
            result.body == null || !allowed()) {
            result.close()
            throw IOException("Invalid video range")
        }
        response = result
        remaining = requireNotNull(result.body).contentLength()
        opened = true
        transferStarted(dataSpec)
        return remaining
    }

    override fun read(buffer: ByteArray, offset: Int, length: Int): Int {
        if (length == 0) return 0
        if (remaining == 0L) return C.RESULT_END_OF_INPUT
        val count = requireNotNull(response?.body).byteStream().read(buffer, offset, length)
        if (count > 0) {
            if (remaining > 0) remaining -= count
            bytesTransferred(count)
        }
        return count
    }

    override fun close() {
        response?.close()
        response = null
        if (opened) {
            opened = false
            transferEnded()
        }
    }
}

@UnstableApi
internal class PlaybackController(
    context: Context,
    private val sessions: SessionManager,
    private val warm: WarmUp,
    base: OkHttpClient
) {
    private val refresh = Mutex()
    private val client = base.newBuilder().followRedirects(false).followSslRedirects(false)
        .retryOnConnectionFailure(false).build()
    private val app = context.applicationContext
    private val state = PlaybackState()
    private var player: ExoPlayer? = null
    private var listener: Player.Listener? = null
    private var cache: SimpleCache? = null
    private var database: StandaloneDatabaseProvider? = null
    private var partition: String? = null
    private var lastVideo: String? = null
    private var resumeAt = 0L
    @Volatile private var checked = false

    fun foreground(active: Boolean) {
        checked = false
        state.foreground = active
        if (!active) player?.pause()
    }

    fun pause(key: PlaybackKey, user: Boolean) {
        if (key != state.current) return
        if (user) state.paused = true else state.dragging = true
        player?.pause()
    }

    fun detach() {
        state.current?.let { key ->
            lastVideo = key.video
            resumeAt = player?.takeIf { it.currentMediaItem?.mediaId == key.video &&
                it.playbackState != Player.STATE_ENDED }?.currentPosition ?: 0L
        }
        state.switch(null)
        checked = false
        player?.let { p ->
            listener?.let { p.removeListener(it) }
            p.stop()
            p.clearVideoSurface()
            p.clearMediaItems()
        }
        listener = null
    }

    fun release() {
        detach()
        player?.release()
        player = null
        cache?.release()
        cache = null
        database?.close()
        database = null
        partition = null
    }

    private fun current(key: PlaybackKey) = state.current == key &&
        sessions.active(key.owner) && sessions.mediaGeneration == key.generation

    suspend fun attach(key: PlaybackKey, url: String, view: SurfaceView,
                       changed: (Boolean) -> Unit, ended: () -> Unit, error: () -> Unit) {
        check(Looper.myLooper() == Looper.getMainLooper())
        if (!sessions.active(key.owner) || sessions.mediaGeneration != key.generation) return
        detach()
        state.switch(key)
        val version = assetVersion(url)
        if (version == null || !state.foreground || refresh.withLock { warm.connect() } != 200 || warm.policy()?.playback != true) {
            if (current(key)) error()
            return
        }
        if (!current(key) || !state.foreground) return
        val prefix = key.owner.userId + "/"
        if (cache == null) {
            val db = StandaloneDatabaseProvider(app)
            database = db
            cache = SimpleCache(File(app.cacheDir, "video-ranges"), LeastRecentlyUsedCacheEvictor(100_000_000L), db)
        }
        val disk = requireNotNull(cache)
        if (partition != prefix) {
            withContext(Dispatchers.IO) {
                disk.keys.filterNot { it.startsWith(prefix) }.forEach(disk::removeResource)
            }
            if (!current(key) || !state.foreground) return
            partition = prefix
        }
        checked = true
        val upstream = DataSource.Factory {
            LeasedSource(client, {
                checked && state.foreground && current(key) && warm.policy()?.playback == true
            }, url)
        }
        val factory = CacheDataSource.Factory().setCache(disk).setUpstreamDataSourceFactory(upstream)
        val item = MediaItem.Builder().setMediaId(key.video).setUri(url).setCustomCacheKey(prefix + version).build()
        val p = player ?: ExoPlayer.Builder(app).setLooper(Looper.getMainLooper())
            .setLoadControl(DefaultLoadControl.Builder().setTargetBufferBytes(16 * 1024 * 1024).build())
            .build().also {
                it.setAudioAttributes(AudioAttributes.DEFAULT, true)
                it.setHandleAudioBecomingNoisy(true)
                player = it
            }
        val callback = object : Player.Listener {
            override fun onIsPlayingChanged(isPlaying: Boolean) {
                if (current(key)) changed(isPlaying)
            }

            override fun onPlaybackStateChanged(playbackState: Int) {
                if (current(key) && playbackState == Player.STATE_ENDED) ended()
            }

            override fun onPlayerError(failure: PlaybackException) {
                if (current(key)) error()
            }
        }
        listener = callback
        p.addListener(callback)
        p.setVideoSurfaceView(view)
        p.setMediaSource(ProgressiveMediaSource.Factory(factory).createMediaSource(item))
        if (lastVideo == key.video && resumeAt > 0L) p.seekTo(resumeAt)
        p.prepare()
        p.playWhenReady = state.ready(key)
    }
}
