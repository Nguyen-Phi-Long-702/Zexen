package com.philong.zexen

import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.credentials.exceptions.GetCredentialCancellationException
import com.philong.zexen.data.remote.api.*
import com.philong.zexen.data.session.*
import com.philong.zexen.di.ClientModule
import com.philong.zexen.di.NetworkModule
import com.philong.zexen.presentation.auth.*
import com.philong.zexen.ui.theme.ZexenTheme
import kotlinx.coroutines.*
import org.junit.Assert.*
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import retrofit2.Response

class AdmissionTest {
    @get:Rule val ui = createComposeRule()
    private lateinit var model: EmailViewModel
    private val store = object : CredentialStore {
        override fun load(): Binding? = null
        override fun save(value: Binding) {}
        override fun clear() {}
    }

    @Before fun setup() {
        check(packagedNotice == "sandbox-v1")
        val api = NetworkModule.authApi(NetworkModule.retrofit(ClientModule.client()))
        val health = object : HealthApi {
            override suspend fun health() = Response.success(HealthResponse("ok"))
            override suspend fun ready() = Response.success(Ready("ready", RuntimePolicy("unreviewed", false, false, 60)))
        }
        ui.runOnIdle { model = EmailViewModel(api, SessionManager(api, store), health) }
        ui.waitUntil(10000) { model.startup.value == 200 }
    }

    private fun click(label: String) {
        ui.onNode(hasText(label) and hasClickAction()).performScrollTo().performClick()
    }

    private fun fill(label: String, value: String) {
        ui.onNodeWithContentDescription(label).performScrollTo().performTextReplacement(value)
    }

    private fun waitForResult() = ui.waitUntil(10000) { !model.state.value.busy }

    @Test fun registerAndSupport() {
        ui.setContent { ZexenTheme { EmailScreen(model) {} } }
        click("Đăng ký bằng mã mời")
        fill("Mã mời", "fixture")
        fill("Email", "trial@example.invalid")
        fill("Mật khẩu", "password")
        fill("Tên người dùng", "tester")
        fill("Tên hiển thị", "Thử")
        ui.onNodeWithText("Đăng ký").assertIsNotEnabled()
        click("Thông báo xử lý dữ liệu")
        click("Đã đọc")
        ui.onNode(isToggleable()).assertIsOff().performScrollTo().performClick()
        ui.onNode(isToggleable()).assertIsOn()
        fill("Email", "other@example.invalid")
        ui.onNode(isToggleable()).assertIsOff()
        click("Thông báo xử lý dữ liệu")
        click("Đã đọc")
        ui.onNode(isToggleable()).performScrollTo().performClick()
        click("Đăng ký")
        ui.waitUntil(10000) { model.sessions.signedIn.value != null }
        click("Hỗ trợ và yêu cầu xóa")
        click("Mở Zalo")
        ui.onNodeWithText("Không mở được Zalo", substring = true).assertExists()
        ui.onNodeWithContentDescription("Quay lại").performClick()
        click("Thông báo xử lý dữ liệu")
        click("Đã đọc")
        click("Đăng xuất")
        ui.onNodeWithText("Hủy").performClick()
        assertNotNull(model.sessions.signedIn.value)
    }

    private fun email(local: String, invite: String? = null, version: String? = null, name: String = "abc") {
        ui.runOnIdle { model.submit("$local@example.invalid", "password", invite, name, "A", version) }
        waitForResult()
    }

    @Test fun imeAndRestoration() {
        val restore = androidx.compose.ui.test.junit4.StateRestorationTester(ui)
        restore.setContent { ZexenTheme { EmailScreen(model) {} } }
        fill("Email", "trial@example.invalid")
        fill("Mật khẩu", "password")
        restore.emulateSavedInstanceStateRestore()
        ui.onNode(hasText("Đăng nhập") and hasClickAction()).assertIsNotEnabled()
        fill("Email", "trial@example.invalid")
        ui.onNode(hasText("Đăng nhập") and hasClickAction()).assertIsNotEnabled()
        fill("Mật khẩu", "password")
        ui.onNodeWithContentDescription("Mật khẩu").performImeAction()
        ui.waitUntil(10000) { model.sessions.signedIn.value != null }
        ui.onNodeWithText("Cài đặt").assertExists()
    }

    @Test fun cancelledPickerCannotReplaceNewLogin() = runBlocking {
        val shown = CompletableDeferred<Unit>()
        val release = CompletableDeferred<Unit>()
        val old = launch(Dispatchers.Main) {
            model.google(null, null, null) { digest ->
                shown.complete(Unit)
                withContext(NonCancellable) { release.await() }
                GoogleChoice("user1", "Thử", "1.$digest")
            }
        }
        withTimeout(10000) { shown.await() }
        ui.runOnIdle { model.cancelSubmit() }
        email("trial")
        val current = model.sessions.signedIn.value
        release.complete(Unit)
        old.join()
        assertNotNull(current)
        assertSame(current, model.sessions.signedIn.value)
        assertFalse(model.sessions.signedIn.value!!.google)
    }

    @Test fun emailNotice() {
        email("renew")
        assertTrue(model.state.value.needsNotice)
        email("renew", version = "wrong")
        assertNull(model.sessions.signedIn.value)
        email("renew", version = packagedNotice)
        assertNotNull(model.sessions.signedIn.value)
    }

    @Test fun refusedRegistration() {
        email("test", "valid")
        assertNull(model.sessions.signedIn.value)
        for (invite in listOf("expired", "used", "wrong")) {
            email("test", invite, packagedNotice)
            assertTrue(model.state.value.error.orEmpty().contains("mã mời"))
        }
        email("test", "valid", packagedNotice, "taken")
        assertTrue(model.state.value.error.orEmpty().startsWith("Tên này"))
        assertNull(model.sessions.signedIn.value)
    }

    @Test fun failuresAndUnsupportedVersion() {
        for ((local, message) in listOf("limited" to "12 giây", "pause" to "sẵn sàng",
            "offline" to "kết nối", "timeout" to "thời gian", "blocked" to "xác minh", "update" to UPDATE)) {
            email(local)
            assertTrue(local, model.state.value.error.orEmpty().contains(message))
        }
        assertTrue(model.state.value.blocked)
        assertNull(model.sessions.signedIn.value)
    }

    private fun google(id: Int, invite: String? = null, version: String? = null) = runBlocking {
        withContext(Dispatchers.Main) {
            model.google(invite, "abc", version) {
                if (id < 0) throw GetCredentialCancellationException()
                GoogleChoice("user$id", "Thử", "$id.$it")
            }
        }
    }

    @Test fun googleSwitchAndInvitation() {
        google(-1)
        assertFalse(model.state.value.busy)
        google(3)
        assertTrue(model.state.value.error.orEmpty().contains("xác minh"))
        google(0)
        assertNotNull(model.state.value.googleName)
        google(1, "invite", packagedNotice)
        assertNull(model.sessions.signedIn.value)
        google(0)
        google(0, "used", packagedNotice)
        assertNull(model.sessions.signedIn.value)
        google(0, "invite", packagedNotice)
        assertTrue(model.sessions.signedIn.value?.google == true)
    }

    @Test fun nonceAndDoubleSubmit() = runBlocking {
        withContext(Dispatchers.Main) {
            model.google(null, null, null) { GoogleChoice("user1", "Thử", "1.wrong") }
            assertNull(model.sessions.signedIn.value)
            model.submit("limited@example.invalid", "password", null, "", "", null)
            model.submit("trial@example.invalid", "password", null, "", "", null)
        }
        waitForResult()
        assertTrue(model.state.value.error.orEmpty().contains("12 giây"))
        assertNull(model.sessions.signedIn.value)
    }

    @Test fun googleNotice() {
        google(4)
        assertTrue(model.state.value.blocked)
        ui.runOnIdle { model.clear() }
        google(2)
        assertTrue(model.state.value.needsNotice)
        google(2, version = "wrong")
        assertNull(model.sessions.signedIn.value)
        google(2, version = packagedNotice)
        assertTrue(model.sessions.signedIn.value?.google == true)
    }
}
