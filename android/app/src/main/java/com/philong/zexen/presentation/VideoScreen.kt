package com.philong.zexen.presentation

import android.content.ActivityNotFoundException
import android.graphics.Bitmap
import android.net.Uri
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts.PickVisualMedia
import androidx.compose.foundation.Image
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.philong.zexen.R
import com.philong.zexen.media.*
import com.philong.zexen.presentation.auth.LoginArt
import java.io.File
import java.util.UUID
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

private sealed interface Phase {
    data object Pick : Phase
    data class Stored(val draft: Draft) : Phase
    data object Restoring : Phase
    data object Reading : Phase
    data class Exporting(val percent: Int?, val preview: Bitmap?) : Phase
    data class Ready(val result: PreparedVideo) : Phase
    data class Failed(val problem: Problem) : Phase
}

@Composable
internal fun VideoScreen(
    sessions: com.philong.zexen.data.session.SessionManager,
    owner: com.philong.zexen.data.session.Owner,
    client: okhttp3.OkHttpClient,
    exit: () -> Unit
) {
    val context = LocalContext.current.applicationContext
    val scope = rememberCoroutineScope()
    var phase by remember { mutableStateOf<Phase>(Phase.Restoring) }
    val store = remember(owner) { DraftStore(context) }
    val posting = remember(owner) { Posting(sessions, owner, store, client) }
    LaunchedEffect(owner) {
        sessions.track(owner, requireNotNull(coroutineContext[Job]))
        val draft = withContext(Dispatchers.IO) {
            try {
                store.read()?.also {
                    require(it.owner == owner.userId && it.session == sessions.sessionFor(owner))
                    require(it.hash() == it.fingerprint)
                }
            } catch (cancel: kotlinx.coroutines.CancellationException) {
                throw cancel
            } catch (_: Exception) {
                runCatching { store.clear() }
                null
            }
        }
        if (sessions.active(owner)) phase = if (draft == null) Phase.Pick else Phase.Stored(draft)
    }
    var work by remember { mutableStateOf<Job?>(null) }
    var confirm by remember { mutableStateOf(false) }
    var last by remember { mutableStateOf<Uri?>(null) }

    fun discard() {
        if (sessions.active(owner)) sessions.nextMedia(owner)
        work?.cancel()
        work = null
        last = null
        confirm = false
        phase = Phase.Pick
    }

    fun back() {
        when (phase) {
            Phase.Pick, Phase.Restoring, is Phase.Stored -> exit()
            is Phase.Ready -> if (File(context.noBackupFilesDir, "draft").exists()) exit() else confirm = true
            is Phase.Exporting -> confirm = true
            else -> discard()
        }
    }

    fun select(uri: Uri) {
        if (!sessions.active(owner)) return
        discard()
        val stamp = sessions.nextMedia(owner)
        fun current() = sessions.active(owner) && stamp == sessions.mediaGeneration
        last = uri
        phase = Phase.Reading
        work = scope.launch {
            sessions.track(owner, requireNotNull(coroutineContext[Job]))
            val directory = File(context.cacheDir, "export-${owner.generation}-$stamp-" + UUID.randomUUID())
            try {
                val result = prepareVideo(context, uri, directory) { percent, preview ->
                    if (current()) phase = Phase.Exporting(percent, preview)
                }
                if (!current()) return@launch
                phase = Phase.Ready(result)
                awaitCancellation()
            } catch (failure: MediaFailure) {
                if (!current()) return@launch
                confirm = false
                phase = Phase.Failed(failure.problem)
            } finally {
                withContext(NonCancellable + Dispatchers.IO) { directory.deleteRecursively() }
            }
        }
    }

    var waiting by remember { mutableStateOf<Long?>(null) }
    val picker = rememberLauncherForActivityResult(PickVisualMedia()) { uri ->
        if (uri != null && waiting == sessions.mediaGeneration && sessions.active(owner)) select(uri)
        waiting = null
    }
    fun pick() {
        try {
            if (!sessions.active(owner)) return
            waiting = sessions.mediaGeneration
            picker.launch(PickVisualMediaRequest(PickVisualMedia.VideoOnly))
        } catch (_: ActivityNotFoundException) {
            discard()
            phase = Phase.Failed(Problem.READ)
        } catch (_: SecurityException) {
            discard()
            phase = Phase.Failed(Problem.READ)
        }
    }

    BackHandler { back() }
    if (confirm) {
        AlertDialog(
            onDismissRequest = { confirm = false },
            title = { Text("Bỏ bản nháp?") },
            text = { Text("Tệp gốc trong thư viện vẫn được giữ lại.") },
            confirmButton = {
                TextButton({ discard() }) { Text("Bỏ bản nháp", color = MaterialTheme.colorScheme.error) }
            },
            dismissButton = { TextButton({ confirm = false }) { Text("Tiếp tục") } }
        )
    }
    val compact = LocalConfiguration.current.screenWidthDp < 350
    val pad = if (compact) 16.dp else 20.dp
    val muted = MaterialTheme.colorScheme.onSurfaceVariant
    Column(Modifier.fillMaxSize()) {
        if (phase == Phase.Pick) {
            Text("Đăng video", Modifier.padding(start = pad, top = 10.dp, bottom = 12.dp),
                fontSize = if (compact) 31.sp else 36.sp, lineHeight = 47.sp,
                fontWeight = FontWeight.SemiBold, letterSpacing = (-1.15).sp)
        } else {
            Row(Modifier.fillMaxWidth().heightIn(min = 56.dp).padding(horizontal = 8.dp),
                verticalAlignment = Alignment.CenterVertically) {
                IconButton({ back() }) { Icon(painterResource(R.drawable.arrow_back), "Quay lại") }
                Text(if (phase is Phase.Ready || phase is Phase.Stored) "Chi tiết video" else "Đăng video", Modifier.weight(1f),
                    textAlign = TextAlign.Center, fontSize = 19.sp, fontWeight = FontWeight.SemiBold,
                    letterSpacing = (-0.42).sp)
                Spacer(Modifier.width(48.dp))
            }
        }
        val failed = phase is Phase.Failed
        Column(Modifier.fillMaxSize().imePadding().verticalScroll(rememberScrollState())
            .padding(horizontal = if (failed) 24.dp else pad, vertical = 16.dp)
            .semantics { liveRegion = LiveRegionMode.Polite },
            horizontalAlignment = if (phase == Phase.Pick) Alignment.Start else Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(if (compact) 12.dp else 16.dp,
                if (failed) Alignment.CenterVertically else Alignment.Top)) {
            when (val current = phase) {
                Phase.Restoring -> CircularProgressIndicator()
                is Phase.Stored -> PostForm(sessions, owner, store, posting, current.draft,
                    { _, _ -> error("missing draft") }, exit)
                Phase.Pick -> {
                    LoginArt()
                    Spacer(Modifier.height(0.dp))
                    Heading("Chọn video từ máy")
                    Text("Video MP4 hoặc WebM định dạng SDR, tối đa 60 giây và 100 MiB.",
                        color = muted, fontSize = 14.sp, lineHeight = 20.sp, letterSpacing = (-0.22).sp)
                    VideoButton("Mở thư viện", true) { pick() }
                }
                is Phase.Failed -> {
                    val (title, detail) = current.problem.message()
                    Icon(painterResource(R.drawable.ph_warning), null, Modifier.size(56.dp),
                        tint = if (isSystemInDarkTheme()) Color(0xFFFFCA70) else Color(0xFFA76500))
                    Text(title, fontWeight = FontWeight.SemiBold, fontSize = 28.sp,
                        lineHeight = 32.sp, textAlign = TextAlign.Center)
                    Text(detail, color = muted, textAlign = TextAlign.Center)
                    if (current.problem == Problem.SPACE && last != null) {
                        VideoButton("Thử lại") { last?.let { select(it) } }
                    } else VideoButton("Chọn video khác") { pick() }
                    TextButton({ discard() }) { Text("Về trang đăng video") }
                }
                is Phase.Ready -> {
                    val result = current.result
                    val info = result.info
                    Image(result.image.asImageBitmap(), "Ảnh bìa", Modifier.fillMaxWidth()
                        .heightIn(max = 320.dp).clip(RoundedCornerShape(28.dp)), contentScale = ContentScale.Fit)
                    Heading("Video đã sẵn sàng")
                    Text("${info.durationUs / 1000} ms · ${info.size.width} × ${info.size.height} · " +
                        "${result.video.bytes} byte", color = muted, textAlign = TextAlign.Center)
                    val source = requireNotNull(last)
                    PostForm(sessions, owner, store, posting, null, { caption, tags ->
                        store.prepare(owner, sessions.sessionFor(owner), result, source, caption, tags)
                    }, exit)
                }
                else -> {
                    val reading = current == Phase.Reading
                    (current as? Phase.Exporting)?.preview?.let { preview ->
                        val width = (LocalConfiguration.current.screenHeightDp * 0.27f).coerceIn(96f, 190f)
                        Image(preview.asImageBitmap(), null, Modifier.width(width.dp)
                            .aspectRatio(9f / 16f).clip(RoundedCornerShape(28.dp)),
                            contentScale = ContentScale.Crop)
                    }
                    Heading(if (reading) "Đang đọc video" else "Đang chuẩn bị video")
                    Text(if (reading) "Đang kiểm tra định dạng, thời lượng và kích thước tệp."
                        else "Điện thoại đang nén video và tạo ảnh bìa.",
                        textAlign = TextAlign.Center, color = muted, fontSize = 14.sp, lineHeight = 20.sp)
                    val percent = (current as? Phase.Exporting)?.percent
                    if (percent == null) CircularProgressIndicator(Modifier.size(24.dp))
                    else Row(Modifier.padding(vertical = 16.dp), verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        LinearProgressIndicator(progress = { percent / 100f }, modifier = Modifier.weight(1f).height(6.dp),
                            color = if (isSystemInDarkTheme()) Color(0xFFFA486D) else Color(0xFFE93860),
                            trackColor = MaterialTheme.colorScheme.outlineVariant)
                        Text("$percent%", fontWeight = FontWeight.SemiBold)
                    }
                    TextButton({ back() }) { Text("Hủy") }
                }
            }
        }
    }
}

@Composable
private fun Heading(text: String) {
    Text(text, fontSize = 25.sp, lineHeight = 29.sp, fontWeight = FontWeight.SemiBold,
        letterSpacing = (-0.625).sp, textAlign = TextAlign.Center)
}

@Composable
private fun VideoButton(title: String, library: Boolean = false, click: () -> Unit) {
    Button(click, Modifier.fillMaxWidth().heightIn(min = 48.dp),
        colors = ButtonDefaults.buttonColors(
            containerColor = if (library) Color(0xFFD62750) else Color(0xFF0071E3), contentColor = Color.White
        )) {
        if (library) {
            Icon(painterResource(R.drawable.ph_image), null, Modifier.size(20.dp))
            Spacer(Modifier.width(8.dp))
        }
        Text(title, fontSize = 16.sp, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.26).sp)
    }
}

private fun Problem.message(): Pair<String, String> = when (this) {
    Problem.READ -> "Cần chọn lại video" to "Zexen không đọc được tệp này. Chọn lại video trong thư viện."
    Problem.LIMIT -> "Video quá lớn" to "Chọn video tối đa 100 MiB và không dài quá 60 giây."
    Problem.COLOR -> "Định dạng chưa hỗ trợ" to "Video dùng HDR hoặc thiếu thông tin màu. Hãy chọn video SDR định dạng MP4 hoặc WebM."
    Problem.UNSUPPORTED -> "Định dạng chưa hỗ trợ" to "Máy không đọc được định dạng này. Chọn video MP4 hoặc WebM khác."
    Problem.SPACE -> "Chưa thể nén video" to "Máy không còn đủ dung lượng. Giải phóng bộ nhớ rồi thử lại."
    Problem.OUTPUT_SIZE -> "Tệp sau nén quá lớn" to "Tệp gửi đi cần nhỏ hơn hoặc bằng 50 MiB. Hãy chọn một video ngắn hơn."
    Problem.EXPORT -> "Chưa thể nén video" to "Máy không xuất được video đúng định dạng. Hãy chọn video khác."
    Problem.COVER -> "Chưa thể tạo ảnh bìa" to "Không lấy được ảnh bìa từ video đã nén. Hãy chọn video khác."
}
