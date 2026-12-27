package com.philong.zexen.presentation.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.philong.zexen.data.remote.api.AuthApi
import com.philong.zexen.data.remote.api.AuthResponse
import com.philong.zexen.data.remote.api.LoginRequest
import com.philong.zexen.data.remote.api.RegisterRequest
import dagger.hilt.android.lifecycle.HiltViewModel
import java.io.IOException
import java.text.Normalizer
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive

internal const val NOTICE = "poc-email-v1"

internal fun String.points() = codePointCount(0, length)

internal fun displayName(value: String): String =
    Normalizer.normalize(value.trim(), Normalizer.Form.NFC)

data class EmailState(
    val busy: Boolean = false,
    val error: String? = null,
    val needsNotice: Boolean = false,
    val signedIn: String? = null
)

@HiltViewModel
class EmailViewModel @Inject constructor(private val api: AuthApi) : ViewModel() {
    private val current = MutableStateFlow(EmailState())
    val state = current.asStateFlow()
    private var credentials: AuthResponse? = null

    fun clear() {
        if (!current.value.busy) {
            credentials = null
            current.value = EmailState()
        }
    }

    fun submit(
        email: String, password: String, invitation: String?, username: String,
        name: String, accepted: Boolean
    ) {
        val before = current.value
        if (before.busy || before.signedIn != null) return
        val register = invitation != null
        val requireConsent = register || before.needsNotice
        if (requireConsent && !accepted) return
        val address = email.trim().lowercase()
        current.value = before.copy(busy = true, error = null)
        viewModelScope.launch {
            val ambiguous = if (register) "Chưa rõ kết quả đăng ký. Hãy thử đăng nhập." else
                "Chưa thể đăng nhập. Hãy kiểm tra kết nối và thử lại."
            try {
                val response = if (invitation != null) {
                    api.register(RegisterRequest(address, password, invitation, username, displayName(name), NOTICE))
                } else {
                    api.login(LoginRequest(address, password, NOTICE.takeIf { requireConsent && accepted }))
                }
                val result = response.body()
                if (response.isSuccessful && result != null && result.session.access.isNotBlank() &&
                    result.session.refresh.isNotBlank() && result.session.ttl > 0 && !result.verified
                ) {
                    credentials = result
                    current.value = EmailState(signedIn = result.user.displayName)
                    return@launch
                }
                val status = response.code()
                val body = response.errorBody()?.use { it.string() }.orEmpty()
                val problem = try {
                    Json.parseToJsonElement(body).jsonObject["error"]?.jsonObject
                } catch (_: IllegalArgumentException) {
                    null
                }
                val code = problem?.get("code")?.jsonPrimitive?.content
                if (code == "NOTICE_ACCEPTANCE_REQUIRED") {
                    val version = problem?.get("details")?.jsonObject?.get("current_notice_version")?.jsonPrimitive?.content
                    current.value = if (version == NOTICE && !register) EmailState(needsNotice = true)
                    else EmailState(error = "Hãy cập nhật APK từ người mời để đọc thông báo mới.")
                    return@launch
                }
                val message = when {
                    status == 429 -> "Bạn đã thử quá nhiều lần. Vui lòng thử lại sau."
                    status == 409 -> "Tên này đã có người dùng. Hãy chọn tên khác."
                    status == 422 -> "Kiểm tra lại thông tin đã nhập."
                    code == "REGISTRATION_NOT_AVAILABLE" -> "Không thể đăng ký. Hãy kiểm tra mã mời hoặc liên hệ người mời."
                    code == "ACCESS_NOT_AVAILABLE" -> "Cần xác minh tài khoản. Hãy liên hệ người mời."
                    status == 401 -> "Chưa thể đăng nhập. Hãy kiểm tra thông tin và thử lại."
                    else -> ambiguous
                }
                current.value = before.copy(error = message)
            } catch (_: IOException) {
                current.value = before.copy(error = ambiguous)
            } catch (_: IllegalArgumentException) {
                current.value = before.copy(error = ambiguous)
            }
        }
    }
}
