package com.philong.zexen.presentation.navigation

import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.*
import androidx.compose.material3.*
import androidx.compose.foundation.layout.heightIn
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.*
import androidx.compose.ui.text.style.TextAlign
import androidx.activity.compose.BackHandler
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import com.philong.zexen.R
import com.philong.zexen.presentation.auth.EmailScreen
import com.philong.zexen.presentation.auth.EmailViewModel
import kotlinx.serialization.Serializable

@Serializable
private object Launch

@Serializable
private object Login

@Composable
fun ZexenNavigation(email: EmailViewModel) {
    val startup by email.startup.collectAsState()
    if (startup != 200) {
        Connection(email, startup)
        return
    }
    val form by email.state.collectAsState()
    val account by email.sessions.signedIn.collectAsState()
    val controller = rememberNavController()
    LaunchedEffect(account?.owner) {
        if (account != null) controller.navigate(Login) { launchSingleTop = true }
    }
    NavHost(controller, startDestination = Launch, modifier = Modifier.safeDrawingPadding()) {
        composable<Launch> {
            Column(
                modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(24.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically)
            ) {
                Image(painterResource(R.drawable.zexen), null, Modifier.size(82.dp))
                Text(
                    stringResource(R.string.app_name),
                    fontSize = 44.sp,
                    fontWeight = FontWeight.SemiBold,
                    letterSpacing = (-2).sp,
                    lineHeight = 57.sp
                )
                TextButton(onClick = { controller.navigate(Login) { launchSingleTop = true } }) {
                    Text(stringResource(R.string.start), fontSize = 15.sp, letterSpacing = (-0.26).sp)
                    Spacer(Modifier.width(8.dp))
                    Icon(painterResource(R.drawable.chevron_right), null, Modifier.size(17.dp))
                }
            }
        }
        composable<Login> {
            if (form.pending && account == null) {
                BackHandler { email.clear() }
                SessionMessage("Đã thoát Zexen", form.error.orEmpty(), false, "Về đăng nhập", email::clear, icon = R.drawable.lock)
            } else {
                key(account?.owner) { EmailScreen(email) { controller.popBackStack() } }
            }
        }
    }
}

@Composable
private fun Connection(email: EmailViewModel, status: Int?) {
    val loading = status == null
    if (loading) BackHandler { email.cancel() }
    val (title, detail) = when (status) {
        null -> "Đang kết nối" to "Lần mở đầu có thể mất đến 90 giây."
        0 -> "Không có kết nối" to "Kiểm tra Wi-Fi hoặc dữ liệu di động rồi thử lại."
        -2 -> "Đã hủy kết nối" to "Bạn có thể thử lại khi sẵn sàng."
        429 -> "Chờ một chút" to "Bạn đã thử quá nhiều lần. Vui lòng thử lại sau."
        else -> "Chưa thể kết nối" to "Dịch vụ chưa sẵn sàng. Vui lòng thử lại sau."
    }
    SessionMessage(title, detail, loading, if (loading) "Hủy" else "Thử lại",
        if (loading) email::cancel else email::connect,
        if (!loading && email.sessions.hasCredential) email::logout else null,
        if (status == 0) R.drawable.wifi_off else R.drawable.cloud_off)
}

@Composable
private fun SessionMessage(
    title: String, detail: String, loading: Boolean, label: String,
    action: () -> Unit, logout: (() -> Unit)? = null, icon: Int
) {
    Column(
        Modifier.fillMaxSize().safeDrawingPadding().verticalScroll(rememberScrollState()).padding(32.dp)
            .semantics { liveRegion = LiveRegionMode.Polite },
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically)
    ) {
        if (loading) CircularProgressIndicator(Modifier.size(28.dp), color = Color(0xFF0071E3), strokeWidth = 2.dp)
        else Icon(painterResource(icon), null, Modifier.size(48.dp))
        Text(title, fontWeight = FontWeight.SemiBold, fontSize = 25.sp, lineHeight = 29.sp,
            letterSpacing = (-0.625).sp, textAlign = TextAlign.Center)
        Text(detail, fontSize = 15.sp, lineHeight = 20.sp, textAlign = TextAlign.Center,
            color = MaterialTheme.colorScheme.onSurfaceVariant)
        Button(
            action,
            Modifier.heightIn(min = 48.dp),
            colors = ButtonDefaults.buttonColors(containerColor = Color(0xFF0071E3), contentColor = Color.White)
        ) { Text(label, fontSize = 15.sp) }
        if (logout != null) TextButton(logout) { Text("Đăng xuất trên máy này") }
    }
}
