package com.philong.zexen.presentation

import android.os.SystemClock
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.os.Handler
import android.os.Looper
import android.view.SurfaceView
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.pager.VerticalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import com.philong.zexen.R
import com.philong.zexen.data.remote.api.Policy
import com.philong.zexen.data.session.Owner
import com.philong.zexen.di.origin
import com.philong.zexen.media.PlaybackController
import com.philong.zexen.media.PlaybackKey
import com.philong.zexen.media.WatchClock
import com.philong.zexen.media.Posting.Companion.awaitBody
import com.philong.zexen.presentation.auth.EmailViewModel
import java.util.UUID
import kotlinx.coroutines.CancellationException
import kotlinx.serialization.json.*
import okhttp3.Request

private data class Clip(
    val id: String, val url: String, val name: String, val caption: String, val duration: Int,
    val author: String, val like: RelationState, val follow: RelationState
)

@androidx.annotation.OptIn(androidx.media3.common.util.UnstableApi::class)
@Composable
internal fun FeedScreen(model: EmailViewModel, owner: Owner, exit: () -> Unit) {
    var refresh by remember { mutableIntStateOf(0) }
    var replay by remember { mutableStateOf(false) }
    key(refresh) {
        Timeline(model, owner, replay, exit) { replay = it; refresh++ }
    }
}

@androidx.annotation.OptIn(androidx.media3.common.util.UnstableApi::class)
@Composable
private fun Timeline(model: EmailViewModel, owner: Owner, replay: Boolean, exit: () -> Unit, reload: (Boolean) -> Unit) {
    val context = LocalContext.current
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    val sessions = model.sessions
    val route = remember { UUID.randomUUID().toString() }
    val controller = remember { PlaybackController(context, sessions, model.warm, model.mediaClient) }
    val generation = remember { sessions.nextFeed(owner) }
    val clips = remember { mutableStateListOf<Clip>() }
    val follows = remember { mutableMapOf<String, RelationState>() }
    val scope = rememberCoroutineScope()
    val pager = rememberPagerState { clips.size }
    var foreground by remember { mutableStateOf(false) }
    var cursor by remember { mutableStateOf<String?>(null) }
    var started by remember { mutableStateOf(false) }
    var empty by remember { mutableStateOf<String?>(null) }
    var expired by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var retry by remember { mutableIntStateOf(0) }
    var playRetry by remember { mutableIntStateOf(0) }
    var failed by remember { mutableStateOf(false) }
    var paused by remember { mutableStateOf(false) }
    var playing by remember { mutableStateOf<PlaybackKey?>(null) }
    var surface by remember { mutableStateOf<SurfaceView?>(null) }
    val current = clips.getOrNull(pager.settledPage)
    var run by remember { mutableIntStateOf(0) }
    val clock = remember(current?.id, run) { current?.let { WatchClock(it.id, it.duration) } }
    val activeClock by rememberUpdatedState(clock)
    var offline by remember { mutableStateOf(false) }
    DisposableEffect(owner) {
        val connectivity = requireNotNull(context.getSystemService(ConnectivityManager::class.java))
        val handler = Handler(Looper.getMainLooper())
        val callback = object : ConnectivityManager.NetworkCallback() {
            override fun onLost(network: Network) {
                offline = true
            }

            override fun onCapabilitiesChanged(network: Network, caps: NetworkCapabilities) {
                val online = caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED)
                if (offline && online && foreground) model.watches.flush(owner, true)
                offline = !online
            }
        }
        offline = connectivity.activeNetwork == null
        connectivity.registerDefaultNetworkCallback(callback, handler)
        onDispose { connectivity.unregisterNetworkCallback(callback) }
    }
    fun finish(watch: WatchClock?) {
        watch?.finish(SystemClock.elapsedRealtime())?.let { model.watches.offer(owner, it) }
    }
    DisposableEffect(clock) { onDispose { finish(clock) } }
    BackHandler { exit() }
    DisposableEffect(lifecycle) {
        val observer = LifecycleEventObserver { _, event ->
            when (event) {
                Lifecycle.Event.ON_RESUME -> {
                    foreground = true
                    model.watches.flush(owner, true)
                    controller.foreground(true)
                }
                Lifecycle.Event.ON_PAUSE -> {
                    foreground = false
                    activeClock?.playing(false, SystemClock.elapsedRealtime())
                    if (playing != null) paused = true
                    controller.foreground(false)
                    controller.detach()
                }
                else -> Unit
            }
        }
        lifecycle.addObserver(observer)
        onDispose {
            lifecycle.removeObserver(observer)
            controller.release()
            finish(activeClock)
            model.watches.flush(owner)
        }
    }
    val need = pager.settledPage >= clips.size - 2
    LaunchedEffect(need, retry, cursor) {
        if (!need || started && cursor == null || error != null) return@LaunchedEffect
        val url = requireNotNull(origin.resolve("feed")).newBuilder().apply {
            if (cursor == null && replay) addQueryParameter("replay", "true")
            if (cursor == null) addQueryParameter("creation_id", route) else addQueryParameter("cursor", cursor)
        }.build()
        val request = Request.Builder().url(url).get().build()
        try {
            val result = sessions.request(owner, request, Policy.Get, SystemClock.elapsedRealtime() + 30000,
                valid = { sessions.feedGeneration == generation }, send = { model.mediaClient.awaitBody(it) })
            if (result.status != 200) {
                if (result.status == 410) {
                    expired = true
                    error = "Phiên đã hết hạn."
                    return@LaunchedEffect
                }
                error = if (result.error?.code == "DEMO_BUDGET_PAUSED") "Đang tạm dừng phát video."
                    else "Không tải được bảng tin."
                return@LaunchedEffect
            }
            val page = Json.parseToJsonElement(requireNotNull(result.body)).jsonObject
            empty = page["empty_reason"]?.jsonPrimitive?.contentOrNull
            val more = page.getValue("has_more").jsonPrimitive.boolean
            val next = page.getValue("next_cursor").jsonPrimitive.contentOrNull
            require(more == (next != null) && (next == null || next != cursor))
            val batch = page.getValue("videos").jsonArray.map { row ->
                val item = row.jsonObject
                val author = item.getValue("user").jsonObject.getValue("id").jsonPrimitive.content
                Clip(item.getValue("id").jsonPrimitive.content, item.getValue("video_url").jsonPrimitive.content,
                    item.getValue("user").jsonObject.getValue("username").jsonPrimitive.content,
                    item.getValue("caption").jsonPrimitive.content, item.getValue("duration_ms").jsonPrimitive.int,
                    author, RelationState(item.getValue("is_liked").jsonPrimitive.boolean,
                        item.getValue("like_count").jsonPrimitive.int),
                    follows.getOrPut(author) { RelationState(item.getValue("is_following_author").jsonPrimitive.boolean, null) })
            }
            if (generation != sessions.feedGeneration || !sessions.active(owner)) return@LaunchedEffect
            val ids = clips.mapTo(mutableSetOf()) { it.id }
            clips.addAll(batch.filter { ids.add(it.id) })
            started = true
            cursor = next
        } catch (cancel: CancellationException) {
            throw cancel
        } catch (_: Exception) {
            error = "Không tải được bảng tin."
        }
    }
    LaunchedEffect(current?.id) {
        failed = false
        paused = false
    }
    LaunchedEffect(surface, foreground, current?.id, pager.isScrollInProgress, paused, playRetry) {
        if (pager.isScrollInProgress || paused) {
            clock?.playing(false, SystemClock.elapsedRealtime())
            playing?.let { controller.pause(it, paused) }
            return@LaunchedEffect
        }
        val view = surface ?: return@LaunchedEffect
        if (!foreground || current == null || failed || !sessions.active(owner)) return@LaunchedEffect
        val key = PlaybackKey(route, owner, sessions.nextMedia(owner), current.id)
        playing = key
        try {
            controller.attach(key, current.url, view, { value ->
                clock?.playing(value, SystemClock.elapsedRealtime())
            }, {
                finish(clock)
                paused = true
                run++
            }) { failed = true }
        } catch (cancel: CancellationException) {
            throw cancel
        } catch (_: Exception) {
            failed = true
        }
    }
    Box(Modifier.fillMaxSize().background(Color.Black)) {
        VerticalPager(state = pager, key = { clips[it].id }, modifier = Modifier.fillMaxSize()) { index ->
            val clip = clips[index]
            Box(Modifier.fillMaxSize()) {
                if (index == pager.settledPage) {
                    AndroidView(factory = { SurfaceView(it).also { view -> surface = view } },
                        modifier = Modifier.fillMaxSize().clickable(onClickLabel = if (paused) "Phát" else "Tạm dừng") { paused = !paused }, onRelease = { if (surface === it) surface = null })
                }
                fun change(follow: Boolean, desired: Boolean) {
                    val target = if (follow) clip.author else clip.id
                    val relation = if (follow) clip.follow else clip.like
                    relation.request(scope, desired) { value ->
                        changeRelation(sessions, owner, model.mediaClient, generation, target, follow, value)
                    }
                }
                Column(Modifier.align(Alignment.CenterEnd).padding(end = 8.dp),
                    horizontalAlignment = Alignment.CenterHorizontally) {
                    IconButton({ change(false, !clip.like.selected) }) {
                        Icon(painterResource(if (clip.like.selected) R.drawable.ph_heart_fill else R.drawable.ph_heart),
                            if (clip.like.selected) "Bỏ thích" else "Thích",
                            tint = if (clip.like.selected) Color(0xFFFF486D) else Color.White)
                    }
                    clip.like.number?.let { Text(it.toString(), color = Color.White) }
                    IconButton({ change(true, !clip.follow.selected) }) {
                        Icon(painterResource(R.drawable.ph_user_plus),
                            if (clip.follow.selected) "Bỏ theo dõi" else "Theo dõi",
                            tint = if (clip.follow.selected) Color(0xFF77DDFF) else Color.White)
                    }
                }
                Column(Modifier.align(Alignment.BottomStart).padding(20.dp)) {
                    clip.like.uncertain?.let { value ->
                        Button({ change(false, value) }) { Text("Thử lại lượt thích") }
                    }
                    clip.follow.uncertain?.let { value ->
                        Button({ change(true, value) }) { Text("Thử lại theo dõi") }
                    }
                    Text("@"+clip.name, color = Color.White, style = MaterialTheme.typography.titleMedium)
                    Text(clip.caption, color = Color.White, maxLines = 4)
                }
            }
        }
        IconButton(exit, Modifier.align(Alignment.TopStart)) {
            Icon(painterResource(R.drawable.arrow_back), "Quay lại", tint = Color.White)
        }
        Text("Dành cho bạn", Modifier.align(Alignment.TopCenter).padding(top = 14.dp), color = Color.White)
        if (offline) Text("Ngoại tuyến", Modifier.align(Alignment.TopCenter).padding(top = 52.dp),
            color = Color.White)
        if (need && cursor != null && error == null) {
            Text("Đang tải thêm video…", Modifier.align(Alignment.BottomCenter).padding(8.dp), color = Color.White)
        }
        Column(Modifier.align(Alignment.Center).padding(20.dp), horizontalAlignment = Alignment.CenterHorizontally) {
            if (failed) {
                Text("Chưa phát được video.", color = Color.White)
                Button({ failed = false; playRetry++ }) { Text("Thử phát lại") }
            } else if (current != null) {
                if (paused) Button({ paused = false }) { Text("Phát") }
            } else if (error == null) {
                if (started) {
                    Text(when (empty) {
                        "ALL_SEEN" -> "Bạn đã xem hết video mới."
                        "EXHAUSTED" -> "Không còn video trong phiên này."
                        else -> "Chưa có video."
                    }, color = Color.White)
                    if (empty == "ALL_SEEN") Button({ reload(true) }) { Text("Xem lại") }
                    else Button({ reload(false) }) { Text("Làm mới") }
                } else CircularProgressIndicator()
            }
            error?.let {
                Text(it, color = Color.White)
                if (expired) Button({ reload(false) }) { Text("Mở phiên mới") }
                else Button({ error = null; retry++; model.watches.flush(owner, true) }) { Text("Thử lại") }
            }
        }
    }
}
