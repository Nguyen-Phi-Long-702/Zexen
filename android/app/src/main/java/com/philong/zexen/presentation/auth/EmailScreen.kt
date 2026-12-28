package com.philong.zexen.presentation.auth

import android.content.Intent
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.semantics.Role
import androidx.activity.compose.BackHandler
import androidx.activity.compose.LocalActivity
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.philong.zexen.R
import kotlinx.coroutines.launch

private val action = Color(0xFF0071E3)
private val muted @Composable get() = MaterialTheme.colorScheme.onSurfaceVariant

@Composable
fun EmailScreen(model: EmailViewModel, exit: () -> Unit) {
    val form by model.state.collectAsState()
    val account by model.sessions.signedIn.collectAsState()
    val state = account?.let { EmailState(signedIn = it.name, googleSignedIn = it.google) } ?: form
    var preparing by remember(state.signedIn) { mutableStateOf(false) }
    val session = account?.owner
    if (preparing && session != null) {
        key(session) {
            com.philong.zexen.presentation.VideoScreen(model.sessions, session) { preparing = false }
        }
        return
    }
    val activity = LocalActivity.current
    val scope = rememberCoroutineScope()
    var emailRegistration by androidx.compose.runtime.saveable.rememberSaveable { mutableStateOf(false) }
    val google = state.googleName != null
    val register = emailRegistration || (google && !state.needsNotice)
    var notice by remember { mutableStateOf(false) }
    var help by remember { mutableStateOf(false) }
    var read by remember(register, google, state.needsNotice, state.blocked) { mutableStateOf(false) }
    var accepted by remember(register, google, state.needsNotice, state.blocked) { mutableStateOf(false) }
    var email by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var invitation by remember { mutableStateOf("") }
    var username by remember { mutableStateOf("") }
    var name by remember { mutableStateOf("") }
    val focus = LocalFocusManager.current
    val compact = LocalConfiguration.current.screenWidthDp < 365
    val login = !register && !state.needsNotice
    val version = packagedNotice.takeIf { read && accepted && !state.blocked }
    val title = when {
        notice -> "Dữ liệu và quyền riêng tư"
        help -> "Hỗ trợ tài khoản"
        state.signedIn != null -> "Cài đặt"
        register && google -> "Hoàn tất hồ sơ"
        register -> "Tạo tài khoản"
        state.needsNotice -> "Dữ liệu và quyền riêng tư"
        else -> ""
    }

    fun signInWithGoogle() {
        val consent = version
        if (activity == null) return
        focus.clearFocus()
        password = ""
        scope.launch {
            model.google(invitation.takeIf { register }, username.takeIf { register }, consent) {
                selectGoogleAccount(activity, it)
            }
        }
    }

    fun switchForm(toRegister: Boolean) {
        focus.clearFocus()
        model.clear()
        email = ""
        password = ""
        invitation = ""
        username = ""
        name = ""
        read = false
        accepted = false
        emailRegistration = toRegister
    }

    val validRegistration = invitation.isNotBlank() && validUsername(username) && (google || validName(name))
    val enabled = !state.busy && !state.blocked && (google || (validEmail(email) && password.points() >= 8)) &&
        (!register || validRegistration) && (login || version != null)
    fun submit() {
        focus.clearFocus()
        if (!enabled) return
        if (google) signInWithGoogle()
        else model.submit(email, password, invitation.takeIf { register }, username, name, version)
        accepted = false
        read = false
    }

    var confirmLogout by remember(session) { mutableStateOf(false) }
    if (confirmLogout) {
        AlertDialog(
            onDismissRequest = { confirmLogout = false },
            title = { Text("Đăng xuất?") },
            text = { Text("Dữ liệu tạm và bản nháp trên máy sẽ bị xóa. Nếu không có mạng, bạn chỉ đăng xuất trên máy này.") },
            confirmButton = {
                TextButton({ confirmLogout = false; model.logout() }) {
                    Text("Đăng xuất", color = MaterialTheme.colorScheme.error)
                }
            },
            dismissButton = { TextButton({ confirmLogout = false }) { Text("Hủy") } }
        )
    }
    fun back() {
        when {
            state.busy -> { model.cancelSubmit(); switchForm(false) }
            notice -> notice = false
            help -> help = false
            state.signedIn != null -> confirmLogout = true
            register || state.needsNotice || state.blocked -> switchForm(false)
            else -> {
                model.clear()
                exit()
            }
        }
    }
    BackHandler { back() }
    LaunchedEffect(state.signedIn) {
        if (state.signedIn != null) {
            password = ""
            invitation = ""
            email = ""
            emailRegistration = false
        }
    }

    Column(Modifier.fillMaxSize().imePadding()) {
        if (title.isNotEmpty()) {
            Row(
                Modifier.fillMaxWidth().heightIn(min = 56.dp).padding(horizontal = 8.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                IconButton(onClick = { back() }, enabled = !state.busy) {
                    Icon(painterResource(R.drawable.arrow_back), "Quay lại")
                }
                Text(title, Modifier.weight(1f), textAlign = TextAlign.Center,
                    fontSize = 19.sp, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.42).sp)
                Spacer(Modifier.width(48.dp))
            }
        }
        if (state.busy) TextButton({ back() }, Modifier.fillMaxWidth()) { Text("Hủy") }
        key(title) {
            Column(
                Modifier.fillMaxWidth().verticalScroll(rememberScrollState())
                    .padding(horizontal = if (compact) 16.dp else if (title.isEmpty()) 24.dp else 20.dp)
                    .padding(top = if (title.isEmpty()) 12.dp else 0.dp, bottom = 24.dp),
                verticalArrangement = Arrangement.spacedBy(if (compact) 12.dp else 16.dp)
            ) content@{
                when {
                    notice -> {
                        Notice()
                        Primary("Đã đọc", true) {
                            read = packagedNotice != null && session == null
                            notice = false
                        }
                    }
                    help -> Support()
                    state.signedIn != null -> {
                        Text("Tài khoản", color = muted, fontSize = 14.sp)
                        Text(state.signedIn.orEmpty())
                        if (!state.googleSignedIn) Text("Email chưa được xác minh quyền sở hữu.", color = muted)
                        Column(Modifier.background(MaterialTheme.colorScheme.surfaceVariant, RoundedCornerShape(20.dp))) {
                            Setting("Hỗ trợ và yêu cầu xóa", R.drawable.lock) { help = true }
                            HorizontalDivider()
                            Setting("Thông báo xử lý dữ liệu", R.drawable.info) { notice = true }
                        }
                        Primary("Chuẩn bị video", true) { preparing = true }
                        OutlinedButton({ confirmLogout = true }, Modifier.fillMaxWidth().heightIn(min = 48.dp)) {
                            Text("Đăng xuất")
                        }
                    }
                    else -> {
                        if (state.blocked || (register && packagedNotice == null)) {
                            Text(UPDATE, Modifier.semantics { liveRegion = LiveRegionMode.Polite })
                            TextButton({ switchForm(false) }) { Text("Về đăng nhập") }
                            return@content
                        }
                        if (register) {
                            if (google) {
                                Row(Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surfaceVariant,
                                    RoundedCornerShape(20.dp)).padding(18.dp, 16.dp),
                                    verticalAlignment = Alignment.CenterVertically,
                                    horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                                    Image(painterResource(R.drawable.google), null, Modifier.size(21.dp))
                                    Text(state.googleName.orEmpty(), fontSize = 14.sp)
                                }
                            } else Text("Dành cho người trên 18 tuổi đã nhận được lời mời.", color = muted)
                            Field("Mã mời", "Nhập mã từ người mời", invitation, !state.busy,
                                type = KeyboardType.Password, error = if (invitation.isNotEmpty() && invitation.isBlank()) "Nhập mã mời." else null) { invitation = it; accepted = false; read = false }
                        } else if (state.needsNotice) {
                            Text("Thay đổi về dữ liệu", fontSize = 23.sp, fontWeight = FontWeight.SemiBold)
                            Text("Hãy đọc phiên bản mới và đăng nhập lại để tiếp tục.", color = muted)
                        } else {
                            if (WindowInsets.ime.getBottom(androidx.compose.ui.platform.LocalDensity.current) == 0) {
                                LoginArt()
                            }
                            Text("Đăng nhập", fontSize = 34.sp, lineHeight = 41.sp,
                                fontWeight = FontWeight.SemiBold, letterSpacing = (-1).sp)
                        }
                        if (!google) {
                            Field("Email", "ban@example.com", email, !state.busy,
                                type = KeyboardType.Email, error = if (email.isNotEmpty() && !validEmail(email))
                                    "Nhập địa chỉ email hợp lệ." else null) { email = it; accepted = false; read = false }
                            Field("Mật khẩu", "Ít nhất 8 ký tự", password, !state.busy,
                                type = KeyboardType.Password, toggle = true,
                                done = if (register) null else ::submit,
                                error = if (password.isNotEmpty() && password.points() < 8)
                                    "Mật khẩu cần ít nhất 8 ký tự." else null) { password = it }
                        }
                        if (register) {
                            Field("Tên người dùng", "3–20 chữ cái không dấu, số hoặc _", username,
                                !state.busy, counter = "${username.points()}/20",
                                done = if (google) ::submit else null,
                                error = if (username.isNotEmpty() && !validUsername(username))
                                    "Dùng 3–20 chữ cái không dấu, số hoặc _."
                                else state.error?.takeIf { it.startsWith("Tên này") }) {
                                    username = it
                                    model.clearUsernameError()
                                }
                            if (!google) Field("Tên hiển thị", "Bạn muốn được gọi là gì?", name, !state.busy,
                                counter = "${displayName(name).points()}/50", done = ::submit,
                                error = if (name.isNotEmpty() && !validName(name))
                                    "Nhập tên từ 1 đến 50 ký tự." else null) { name = it }
                        }
                        if (!login) {
                            Row(Modifier.fillMaxWidth().heightIn(min = 58.dp).clickable(!state.busy) {
                                focus.clearFocus()
                                notice = true
                            }, verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                                Icon(painterResource(R.drawable.info), null, Modifier.size(21.dp))
                                Text(if (register) "Thông báo xử lý dữ liệu" else "Đọc thông báo mới",
                                    Modifier.weight(1f), fontSize = 16.sp)
                                Icon(painterResource(R.drawable.chevron_right), null, Modifier.size(17.dp))
                            }
                            Row(Modifier.fillMaxWidth().heightIn(min = 48.dp)
                                .toggleable(accepted, enabled = !state.busy, role = Role.Checkbox) {
                                focus.clearFocus()
                                if (read) accepted = it else notice = true
                            }, verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                                Checkbox(checked = accepted, onCheckedChange = null,
                                    colors = CheckboxDefaults.colors(checkedColor = action, checkmarkColor = Color.White))
                                Text(if (register) "Tôi đã đọc và đồng ý với thông báo xử lý dữ liệu."
                                    else "Tôi đã đọc và đồng ý với phiên bản mới.", fontSize = 14.sp)
                            }
                        }
                        state.error?.takeUnless { it.startsWith("Tên này") }?.let {
                            Text(it, Modifier.fillMaxWidth().semantics { liveRegion = LiveRegionMode.Polite }
                                .background(MaterialTheme.colorScheme.surfaceVariant)
                                .padding(16.dp, 12.dp), fontSize = 14.sp)
                        }
                        val label = when {
                            state.busy -> if (register) "Đang đăng ký…" else "Đang đăng nhập…"
                            google && register -> "Tiếp tục"
                            register -> "Đăng ký"
                            state.needsNotice -> "Đăng nhập lại"
                            else -> "Đăng nhập"
                        }
                        Primary(label, enabled, ::submit)
                        if (!state.needsNotice) {
                            if (login) {
                                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(14.dp),
                                    verticalAlignment = Alignment.CenterVertically) {
                                    HorizontalDivider(Modifier.weight(1f))
                                    Text("hoặc", color = muted, fontSize = 14.sp)
                                    HorizontalDivider(Modifier.weight(1f))
                                }
                                OutlinedButton({ signInWithGoogle() }, Modifier.fillMaxWidth().heightIn(min = 48.dp),
                                    enabled = !state.busy && activity != null,
                                    colors = ButtonDefaults.outlinedButtonColors(contentColor = MaterialTheme.colorScheme.onSurface)) {
                                    Image(painterResource(R.drawable.google), null, Modifier.size(21.dp))
                                    Spacer(Modifier.width(8.dp))
                                    Text("Tiếp tục với Google", fontSize = 16.sp, fontWeight = FontWeight.SemiBold,
                                        letterSpacing = (-0.26).sp)
                                }
                            }
                            TextButton({ switchForm(!register) }, Modifier.fillMaxWidth(), enabled = !state.busy) {
                                Text(if (register) "Đã có tài khoản? Đăng nhập" else "Đăng ký bằng mã mời", fontSize = 15.sp)
                            }
                            if (login) {
                                TextButton({ help = true }, Modifier.fillMaxWidth(), enabled = !state.busy) {
                                    Text("Cần hỗ trợ đăng nhập?", fontSize = 15.sp)
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun Setting(label: String, icon: Int, open: () -> Unit) {
    Row(Modifier.fillMaxWidth().clickable(role = Role.Button, onClick = open)
        .heightIn(min = 58.dp).padding(16.dp), verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Icon(painterResource(icon), null, Modifier.size(21.dp))
        Text(label, Modifier.weight(1f))
        Icon(painterResource(R.drawable.chevron_right), null, Modifier.size(17.dp))
    }
}

@Composable
private fun Notice() {
    val version = packagedNotice
    if (version == null) {
        Text("Chưa có thông báo được duyệt trong bản này. $UPDATE")
        return
    }
    Text("Bản mô phỏng · $version", color = muted)
    Text("Dữ liệu của bạn", fontSize = 23.sp, fontWeight = FontWeight.SemiBold)
    Text("Chỉ dành cho người trên 18 tuổi được mời tại Việt Nam. Chỉ nhập dữ liệu giả. Bản thử này mô phỏng đăng nhập, không kết nối dịch vụ.")
    Text("Dự kiến Render và Supabase tại Singapore xử lý thông tin đăng nhập, hồ sơ và phiên tối đa 7 ngày. Google cung cấp mã định danh và email khi đăng nhập qua Google. Máy chủ ghi phiên bản và thời điểm đồng ý.")
    Text("Video, ảnh, chú thích, bình luận và tương tác dùng để hiển thị, gợi ý và xử lý vi phạm. Chỉ đăng nội dung và âm thanh bạn có quyền chia sẻ. Cần sự đồng ý của người xuất hiện.")
    Text("Tệp trên CDN công khai của Cloudinary có thể bị tải và chia sẻ. Ẩn hoặc xóa không thu hồi ngay bản đã tải hoặc lưu đệm. Vùng và giới hạn dịch vụ chưa chốt. Chưa mở đăng video.")
    Text("Thời gian lưu dự kiến", fontWeight = FontWeight.SemiBold)
    Text("Giữ sự kiện xem chi tiết 90 ngày hoặc xóa sớm khi xóa tài khoản. Sổ lượt xem theo ngày gắn với tài khoản và video. Giữ nhật ký quản trị đã lược dữ liệu nhạy cảm 90 ngày, bản sao mã hóa tối đa 7 ngày và dấu xóa ít nhất 30 ngày sau khi mọi bản sao có thể phục hồi hết hạn. Xóa ở nhà cung cấp có thể mất thêm thời gian.")
    Support()
}

@Composable
private fun Support() {
    val activity = LocalActivity.current
    var unavailable by remember { mutableStateOf(false) }
    Text("Đăng nhập bằng email", fontWeight = FontWeight.SemiBold)
    Text("Zexen chưa xác minh quyền sở hữu email. Chỉ địa chỉ email không đủ để lấy lại tài khoản. Hãy đăng nhập bằng phương thức đã được duyệt.")
    Text("Khôi phục hoặc yêu cầu xóa", fontWeight = FontWeight.SemiBold)
    Text("Mở lại cuộc trò chuyện Zalo riêng đã nhận lời mời. Quản trị viên cần xác minh bạn qua kênh đó. Không gửi mật khẩu, mã mời hay mã đăng nhập.")
    OutlinedButton({
        val launch = Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_LAUNCHER).setPackage("com.zing.zalo")
        unavailable = try {
            activity?.startActivity(launch)
            activity == null
        } catch (_: android.content.ActivityNotFoundException) {
            true
        } catch (_: SecurityException) {
            true
        }
    }, Modifier.fillMaxWidth().heightIn(min = 48.dp)) { Text("Mở Zalo") }
    if (unavailable) Text("Không mở được Zalo. Hãy dùng thiết bị đã nhận lời mời hoặc quay lại.",
        Modifier.semantics { liveRegion = LiveRegionMode.Polite })
}

@Composable
internal fun LoginArt() {
    val height = (LocalConfiguration.current.screenHeightDp * 0.19f).coerceIn(96f, 170f).dp
    BoxWithConstraints(Modifier.fillMaxWidth().padding(top = 8.dp, bottom = 10.dp)) {
        val width = maxWidth
        Row(Modifier.fillMaxWidth().height(height), Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally),
            verticalAlignment = Alignment.CenterVertically) {
            listOf(R.drawable.auth_desk, R.drawable.auth_travel, R.drawable.auth_food).forEachIndexed { i, photo ->
                val middle = i == 1
                Image(painterResource(photo), null, Modifier
                    .size(width * (if (middle) 0.28f else 0.25f), height * (if (middle) 1f else 0.85f))
                    .offset(y = if (middle) 0.dp else 6.dp).rotate((i - 1) * 10f)
                    .clip(RoundedCornerShape(20.dp)), contentScale = ContentScale.Crop)
            }
        }
    }
}

@Composable
private fun Primary(label: String, enabled: Boolean, click: () -> Unit) {
    Button(click, Modifier.fillMaxWidth().heightIn(min = 48.dp), enabled = enabled,
        colors = ButtonDefaults.buttonColors(containerColor = action, contentColor = Color.White)) {
        Text(label, fontSize = 16.sp, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.26).sp)
    }
}

@Composable
private fun Field(
    label: String, hint: String, value: String, enabled: Boolean, type: KeyboardType = KeyboardType.Text,
    toggle: Boolean = false, counter: String? = null, error: String? = null, done: (() -> Unit)? = null, change: (String) -> Unit
) {
    var reveal by remember { mutableStateOf(false) }
    val palette = MaterialTheme.colorScheme
    val shape = RoundedCornerShape(16.dp)
    Column {
        Row(Modifier.padding(start = 4.dp, end = 4.dp, bottom = 7.dp)) {
            Text(label, Modifier.weight(1f), fontSize = 14.sp, fontWeight = FontWeight.SemiBold)
            if (counter != null) Text(counter, color = muted, fontSize = 13.sp)
        }
        BasicTextField(
            value, change, Modifier.fillMaxWidth().semantics { contentDescription = label },
            enabled = enabled, singleLine = true, keyboardOptions = KeyboardOptions(keyboardType = type,
                imeAction = if (done == null) ImeAction.Next else ImeAction.Done),
            keyboardActions = KeyboardActions(onDone = { done?.invoke() }),
            visualTransformation = if (type == KeyboardType.Password && !reveal)
                PasswordVisualTransformation() else VisualTransformation.None,
            textStyle = TextStyle(color = palette.onSurface, fontSize = 16.sp, letterSpacing = (-0.22).sp),
            cursorBrush = SolidColor(palette.primary),
            decorationBox = { input ->
                Row(Modifier.heightIn(min = 50.dp).background(palette.surfaceVariant, shape)
                    .border(1.dp, if (error == null) palette.outlineVariant else palette.error, shape)
                    .padding(start = 16.dp, end = if (toggle) 0.dp else 16.dp),
                    verticalAlignment = Alignment.CenterVertically) {
                    Box(Modifier.weight(1f)) {
                        if (value.isEmpty()) Text(hint, color = muted, fontSize = 16.sp, maxLines = 1)
                        input()
                    }
                    if (toggle) {
                        IconButton({ reveal = !reveal }, enabled = enabled) {
                            Icon(painterResource(if (reveal) R.drawable.visibility_off else R.drawable.visibility),
                                if (reveal) "Ẩn mật khẩu" else "Hiện mật khẩu", Modifier.size(21.dp))
                        }
                    }
                }
            }
        )
        if (error != null) Text(error, Modifier.padding(4.dp, 6.dp).semantics { liveRegion = LiveRegionMode.Polite }, color = palette.error, fontSize = 13.sp)
    }
}
