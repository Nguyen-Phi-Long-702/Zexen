package com.philong.zexen.presentation.auth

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
    var emailRegistration by remember { mutableStateOf(false) }
    val google = state.googleName != null
    val register = emailRegistration || (google && !state.needsNotice)
    var notice by remember { mutableStateOf(false) }
    var help by remember { mutableStateOf(false) }
    var read by remember(register, state.needsNotice) { mutableStateOf(false) }
    var accepted by remember(register, state.needsNotice) { mutableStateOf(false) }
    var email by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var invitation by remember { mutableStateOf("") }
    var username by remember { mutableStateOf("") }
    var name by remember { mutableStateOf("") }
    val focus = LocalFocusManager.current
    val compact = LocalConfiguration.current.screenWidthDp < 365
    val login = !register && !state.needsNotice
    val reenter = remember(state.needsNotice) { state.needsNotice && password.isEmpty() }
    val title = when {
        notice -> "Thông báo xử lý dữ liệu"
        help -> "Hỗ trợ đăng nhập"
        state.signedIn != null -> "Tài khoản"
        register && google -> "Hoàn tất hồ sơ"
        register -> "Tạo tài khoản"
        state.needsNotice -> "Dữ liệu và quyền riêng tư"
        else -> ""
    }

    fun signInWithGoogle() {
        if (activity == null) return
        focus.clearFocus()
        password = ""
        scope.launch {
            model.google(invitation.takeIf { register }, username.takeIf { register }, read && accepted) {
                selectGoogleAccount(activity, it)
            }
        }
    }

    fun switchForm(toRegister: Boolean) {
        focus.clearFocus()
        model.clear()
        password = ""
        invitation = ""
        username = ""
        name = ""
        read = false
        accepted = false
        emailRegistration = toRegister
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
            state.busy -> return
            notice -> notice = false
            help -> help = false
            state.signedIn != null -> confirmLogout = true
            register || state.needsNotice -> switchForm(false)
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
        key(title) {
            Column(
                Modifier.fillMaxWidth().verticalScroll(rememberScrollState())
                    .padding(horizontal = if (compact) 16.dp else if (title.isEmpty()) 24.dp else 20.dp)
                    .padding(top = if (title.isEmpty()) 12.dp else 0.dp, bottom = 24.dp),
                verticalArrangement = Arrangement.spacedBy(if (compact) 12.dp else 16.dp)
            ) {
                when {
                    notice -> {
                        Text("Bản thử nội bộ · ${if (google) GOOGLE_NOTICE else NOTICE}", fontWeight = FontWeight.SemiBold)
                        if (google) {
                            Text("Zexen dành cho người từ 18 tuổi được mời tại Việt Nam. Chỉ dùng tài khoản thử. Google cung cấp mã định danh và email để xác thực. Tên người dùng là tên hiển thị ban đầu.")
                        } else {
                            Text("Zexen dành cho người từ 18 tuổi được mời tại Việt Nam. Chỉ dùng dữ liệu thử. Email và mật khẩu dùng để đăng nhập. Email chưa được xác minh quyền sở hữu.")
                        }
                        Text("Render và Supabase tại Singapore xử lý thông tin đăng nhập, hồ sơ và phiên. Phiên ứng dụng tối đa 7 ngày. Zexen ghi phiên bản và thời điểm bạn đồng ý.")
                        Text("Khi mở tính năng đăng bài, video, ảnh và tương tác sẽ dùng để hiển thị, gợi ý nội dung và xử lý vi phạm. Tệp trên CDN công khai của Cloudinary có thể bị tải và chia sẻ. Xóa bài không thu hồi bản sao đã tải.")
                        Text("Dự kiến giữ sự kiện xem và nhật ký quản trị 90 ngày, bản sao lưu tối đa 7 ngày. Việc xóa tại nhà cung cấp có thể mất thêm thời gian.")
                        Support()
                        Primary("Đã đọc", true) { read = true; notice = false }
                    }
                    help -> Support()
                    state.signedIn != null -> {
                        Text("Đã đăng nhập", fontSize = 24.sp, fontWeight = FontWeight.SemiBold)
                        Text(state.signedIn.orEmpty())
                        if (!state.googleSignedIn) Text("Email chưa được xác minh quyền sở hữu.", color = muted)
                        Primary("Đăng video", true) { preparing = true }
                        OutlinedButton({ confirmLogout = true }, Modifier.fillMaxWidth().heightIn(min = 48.dp)) {
                            Text("Đăng xuất")
                        }
                    }
                    else -> {
                        if (register) {
                            if (google) {
                                Row(Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surfaceVariant,
                                    RoundedCornerShape(20.dp)).padding(18.dp, 16.dp),
                                    verticalAlignment = Alignment.CenterVertically,
                                    horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                                    Image(painterResource(R.drawable.google), null, Modifier.size(21.dp))
                                    Text(state.googleName.orEmpty(), fontSize = 14.sp)
                                }
                            } else Text("Dành cho người từ 18 tuổi đã nhận được lời mời.", color = muted)
                            Field("Mã mời", "Nhập mã từ người mời", invitation, !state.busy,
                                type = KeyboardType.Password) { invitation = it }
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
                        if (!google && (!state.needsNotice || reenter)) {
                            Field("Email", "ban@example.com", email, !state.busy,
                                type = KeyboardType.Email) { email = it }
                            Field("Mật khẩu", "Ít nhất 8 ký tự", password, !state.busy,
                                type = KeyboardType.Password, toggle = true) { password = it }
                        }
                        if (register) {
                            Field("Tên người dùng", "3–20 chữ cái không dấu, số hoặc _", username,
                                !state.busy, counter = "${username.points()}/20",
                                error = state.error?.takeIf { it.startsWith("Tên này") }) { username = it }
                            if (!google) Field("Tên hiển thị", "Bạn muốn được gọi là gì?", name, !state.busy,
                                counter = "${displayName(name).points()}/50") { name = it }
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
                            Row(Modifier.fillMaxWidth().heightIn(min = 48.dp).clickable(!state.busy) {
                                if (read) accepted = !accepted else notice = true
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
                        val validRegistration = invitation.isNotBlank() &&
                            username.matches(Regex("[A-Za-z0-9_]{3,20}")) && (google || displayName(name).points() in 1..50)
                        val enabled = !state.busy && (google || (email.trim().contains('@') && password.points() >= 8)) &&
                            (!register || validRegistration) && (login || (read && accepted))
                        val label = when {
                            state.busy -> if (register) "Đang đăng ký…" else "Đang đăng nhập…"
                            google && register -> "Tiếp tục"
                            register -> "Đăng ký"
                            state.needsNotice -> "Đăng nhập lại"
                            else -> "Đăng nhập"
                        }
                        Primary(label, enabled) {
                            focus.clearFocus()
                            if (google) signInWithGoogle()
                            else model.submit(email, password, invitation.takeIf { register }, username, name, read && accepted)
                        }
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
private fun Support() {
    Text("Liên hệ riêng với quản trị viên qua cuộc trò chuyện Zalo đã nhận lời mời để được hỗ trợ hoặc yêu cầu xóa tài khoản. Không gửi mật khẩu hay mã đăng nhập.")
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
    toggle: Boolean = false, counter: String? = null, error: String? = null, change: (String) -> Unit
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
            enabled = enabled, singleLine = true, keyboardOptions = KeyboardOptions(keyboardType = type),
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
        if (error != null) Text(error, Modifier.padding(4.dp, 6.dp), color = palette.error, fontSize = 13.sp)
    }
}
