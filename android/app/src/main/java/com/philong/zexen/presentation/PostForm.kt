package com.philong.zexen.presentation

import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.philong.zexen.data.session.Owner
import com.philong.zexen.data.session.SessionManager
import com.philong.zexen.media.*
import com.philong.zexen.presentation.auth.noticeParagraphs
import com.philong.zexen.presentation.auth.packagedNotice
import kotlinx.coroutines.*

@Composable
internal fun PostForm(
    sessions: SessionManager, owner: Owner, store: DraftStore, posting: Posting, saved: Draft?,
    create: (String, List<String>) -> Draft, exit: () -> Unit
) {
    var caption by remember { mutableStateOf(saved?.caption.orEmpty()) }
    var tags by remember { mutableStateOf(saved?.tags?.joinToString(" ") { "#$it" }.orEmpty()) }
    var draft by remember { mutableStateOf(saved) }
    var notice by remember { mutableStateOf(false) }
    var accepted by remember { mutableStateOf(false) }
    var outcome by remember { mutableStateOf(if (saved?.submitted == true) Outcome.Unknown else Outcome.Saved) }
    var removedPost by remember { mutableStateOf(false) }
    var failure by remember { mutableStateOf(false) }
    var task by remember { mutableStateOf<Job?>(null) }
    var verifying by remember { mutableStateOf(saved != null) }
    LaunchedEffect(saved) {
        if (saved != null) {
            sessions.track(owner, currentCoroutineContext().job)
            val validCopy = withContext(Dispatchers.IO) { store.valid(saved) }
            if (!validCopy && !saved.submitted) outcome = Outcome.Missing
        }
        verifying = false
    }
    if (verifying) {
        CircularProgressIndicator()
        Text("Đang kiểm tra bản nháp")
        return
    }
    val scope = rememberCoroutineScope()
    val text = normalizePost(caption)
    val parsed = parseTags(tags)
    val valid = text.isNotBlank() && text.codePointCount(0, text.length) <= 300 && parsed != null
    val busy = outcome in listOf(Outcome.Sending, Outcome.Checking, Outcome.Cancelling)
    val terminal = outcome == Outcome.Removed || outcome == Outcome.Published

    fun act(action: Outcome) {
        val prior = task
        if (prior?.isActive == true && action != Outcome.Cancelling) return
        failure = false
        outcome = action
        task = scope.launch {
            sessions.track(owner, currentCoroutineContext().job)
            try {
                if (action == Outcome.Cancelling) prior?.cancelAndJoin()
                val current = withContext(Dispatchers.IO) {
                    val d = store.read() ?: create(text, requireNotNull(parsed))
                    require(d.owner == owner.userId && d.session == sessions.sessionFor(owner))
                    when (action) {
                        Outcome.Cancelling -> if (d.submitted) d.copy(cancel = true).also(store::save) else d
                        else -> d
                    }
                }
                draft = current
                val status = withContext(Dispatchers.IO) {
                    when (action) {
                        Outcome.Sending -> posting.send(current)
                        Outcome.Cancelling, Outcome.Checking -> if (current.submitted) posting.checkStatus(current) else Outcome.Removed
                        Outcome.Removed -> Outcome.Removed
                        else -> Outcome.Saved
                    }
                }
                draft = withContext(Dispatchers.IO) {
                    if (status == Outcome.Removed || status == Outcome.Published) {
                        store.clear()
                        null
                    } else store.read()
                }
                removedPost = current.submitted
                outcome = status
                if (action == Outcome.Saved || action == Outcome.Removed) exit()
            } catch (cancel: CancellationException) {
                throw cancel
            } catch (_: Exception) {
                failure = true
                draft = withContext(Dispatchers.IO) { runCatching { store.read() }.getOrNull() }
                outcome = if (draft?.submitted == true) Outcome.Unknown else Outcome.Saved
            }
        }
    }

    androidx.activity.compose.BackHandler(draft != null || busy || terminal) { if (!busy) exit() }
    val sent = draft?.submitted == true
    val cancel = draft?.cancel == true
    if (!busy && !terminal && !sent && draft == null) {
        OutlinedTextField(caption, { caption = it.take(1200) }, Modifier.fillMaxWidth(),
            label = { Text("Chú thích") }, placeholder = { Text("Viết chú thích cho video…") },
            supportingText = { Text("${text.codePointCount(0, text.length)}/300") }, minLines = 2)
        OutlinedTextField(tags, { tags = it.take(1000) }, Modifier.fillMaxWidth(), label = { Text("Hashtag") },
            placeholder = { Text("#ChủĐề") }, isError = parsed == null, supportingText = {
                Text(if (parsed == null) "Chỉ dùng chữ, số và dấu gạch dưới." else "Tối đa 10 hashtag, mỗi hashtag 1–30 ký tự.")
            })
    } else if (draft != null && !terminal) {
        Text(caption)
        Text(tags)
    }
    if (failure) Text("Không thể hoàn tất. Hãy kiểm tra kết nối, tệp và dung lượng trống.")
    if (busy) CircularProgressIndicator()
    Text(when (outcome) {
        Outcome.Sending -> "Đang tải lên"
        Outcome.Checking -> "Đang kiểm tra trạng thái"
        Outcome.Cancelling -> "Đang xác nhận hủy"
        Outcome.Processing -> "Đang xử lý. Kiểm tra trạng thái trước khi thử lại."
        Outcome.Published -> "Video đã được đăng."
        Outcome.Failed -> "Tải lên thất bại. Có thể thử lại với cùng mã đăng."
        Outcome.Unknown -> if (cancel) "Chưa xác nhận hủy. Video có thể vẫn hiển thị." else "Chưa rõ kết quả đăng."
        Outcome.Removed -> if (removedPost) "Video đã ngừng hiển thị. Tệp có thể vẫn đang được xóa." else "Đã bỏ bản nháp."
        Outcome.Missing -> "Không còn quyền đọc hoặc tệp đã đổi. Hãy chọn lại video."
        Outcome.Paused -> "Tạm dừng tải lên. Hãy kiểm tra kết nối và hạn mức."
        Outcome.Saved -> "Bạn cần có quyền chia sẻ hình ảnh và âm thanh trong video."
    })
    if (terminal) {
        Button(exit) { Text("Xong") }
        return
    }
    if (!busy && (!sent || outcome == Outcome.Failed) && !cancel) {
        TextButton({ notice = !notice }) { Text("Quyền sử dụng nội dung") }
        if (notice) noticeParagraphs.forEach { Text(it) }
        if (packagedNotice != null && noticeParagraphs.isNotEmpty()) {
            Row(verticalAlignment = androidx.compose.ui.Alignment.CenterVertically) {
                Checkbox(accepted, { accepted = it }, enabled = notice)
                Text("Tôi đã đọc thông báo và có quyền đăng video.")
            }
            Button({ act(Outcome.Sending) }, Modifier.fillMaxWidth().heightIn(min = 48.dp),
                enabled = valid && accepted && outcome != Outcome.Missing) { Text(if (sent) "Thử tải lại" else "Đăng video") }
        } else Text("Chưa mở đăng video. Bạn vẫn có thể lưu bản nháp.")
        if (draft == null) TextButton({ act(Outcome.Saved) }, enabled = valid) { Text("Lưu bản nháp") }
        else if (!sent) TextButton({ act(Outcome.Removed) }) { Text("Bỏ bản nháp") }
    }
    if (sent && !busy) Button({ act(Outcome.Checking) }) { Text("Kiểm tra trạng thái") }
    if ((sent || outcome == Outcome.Sending && draft != null) && !cancel && outcome != Outcome.Cancelling) {
        TextButton({ act(Outcome.Cancelling) }) { Text("Hủy đăng") }
    }
    if (draft != null && !busy) TextButton(exit) { Text("Quay lại") }
}
