package com.philong.zexen.presentation.auth

import androidx.credentials.exceptions.GetCredentialCancellationException
import androidx.credentials.exceptions.GetCredentialException
import androidx.credentials.exceptions.NoCredentialException
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.google.android.libraries.identity.googleid.GoogleIdTokenCredential
import com.google.android.libraries.identity.googleid.GoogleIdTokenParsingException
import com.philong.zexen.data.remote.api.AuthApi
import com.philong.zexen.data.remote.api.GoogleRequest
import com.philong.zexen.data.remote.api.WarmUp
import com.philong.zexen.data.remote.api.HealthApi
import com.philong.zexen.data.remote.api.problem
import com.philong.zexen.data.session.*
import kotlinx.coroutines.Job
import com.philong.zexen.data.remote.api.LoginRequest
import com.philong.zexen.data.remote.api.RegisterRequest
import dagger.hilt.android.lifecycle.HiltViewModel
import java.io.IOException
import java.text.Normalizer
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

internal const val NOTICE = "poc-email-v1"

internal fun String.points() = codePointCount(0, length)

internal fun displayName(value: String): String =
    Normalizer.normalize(value.trim(), Normalizer.Form.NFC)

data class EmailState(
    val busy: Boolean = false,
    val error: String? = null,
    val needsNotice: Boolean = false,
    val googleName: String? = null,
    val googleSignedIn: Boolean = false,
    val pending: Boolean = false,
    val signedIn: String? = null
)

@HiltViewModel
class EmailViewModel @Inject constructor(
    private val api: AuthApi, internal val sessions: SessionManager, health: HealthApi
) : ViewModel() {
    private val current = MutableStateFlow(EmailState())
    val state = current.asStateFlow()
    private var selectedGoogleId: String? = null
    private val warm = WarmUp(health)
    private var connecting: Job? = null
    private val connection = MutableStateFlow<Int?>(null)
    val startup = connection.asStateFlow()

    init { connect() }

    fun connect() {
        if (connecting?.isActive == true) return
        connection.value = null
        connecting = viewModelScope.launch {
            if (!sessions.prepare()) {
                connection.value = -1
                return@launch
            }
            val status = warm.connect()
            connection.value = if (status == 200 && !sessions.restore()) 503 else status
        }
    }

    fun cancel() {
        connecting?.cancel()
        connection.value = -2
    }

    fun logout() {
        val stamp = sessions.generation
        selectedGoogleId = null
        current.value = EmailState(error = "Đang đăng xuất trên máy này…")
        viewModelScope.launch {
            val outcome = sessions.logout(stamp)
            if (sessions.generation != stamp + 1 || current.value.busy) return@launch
            current.value = EmailState(pending = outcome == Logout.Pending, error = when (outcome) {
                Logout.Confirmed -> "Đã đăng xuất trên máy này và máy chủ."
                Logout.Pending -> "Phiên Zexen đã kết thúc. Dịch vụ đăng nhập chưa xác nhận thu hồi phiên bên họ."
                Logout.Offline -> "Đã đăng xuất trên máy này. Không có kết nối để xác nhận với máy chủ."
                Logout.Unknown -> "Đã đăng xuất trên máy này. Chưa thể xác nhận đăng xuất trên máy chủ."
                Logout.CleanupFailed -> "Chưa thể xác nhận đã xóa dữ liệu trên máy này."
            })
            if (startup.value != 200) connect()
        }
    }

    fun clear() {
        if (!current.value.busy) {
            selectedGoogleId = null
            current.value = EmailState()
        }
    }

    internal suspend fun google(
        invitation: String?, username: String?, accepted: Boolean,
        select: suspend (String) -> GoogleIdTokenCredential
    ) {
        val before = current.value
        val stamp = sessions.generation
        if (before.busy || sessions.signedIn.value != null || startup.value != 200) return
        val register = before.googleName != null && !before.needsNotice
        if ((register || before.needsNotice) && !accepted) return
        if (register && (invitation.isNullOrBlank() || username.isNullOrBlank())) return
        current.value = before.copy(busy = true, error = null)
        val retry = "Chưa thể đăng nhập. Hãy chọn lại tài khoản Google."
        val limited = "Bạn đã thử quá nhiều lần. Vui lòng thử lại sau."
        try {
            val response = api.challenge()
            val challenge = response.body()
            if (challenge == null || challenge.ttl != 600 || challenge.nonce.isBlank() || challenge.id.isBlank()) {
                response.problem()
                current.value = before.copy(error = if (response.code() == 429) limited else retry)
                return
            }
            val credential = select(nonceDigest(challenge.nonce))
            if (selectedGoogleId != null && selectedGoogleId != credential.id) {
                current.value = before.copy(error = "Hãy chọn đúng tài khoản trước đó hoặc quay lại để đổi tài khoản.")
                return
            }
            val result = sessions.login(stamp, true, register) {
                api.google(GoogleRequest(
                    challenge.id, challenge.nonce, credential.idToken,
                    invitation.takeIf { register }, username.takeIf { register },
                    GOOGLE_NOTICE.takeIf { accepted && (register || before.needsNotice) }
                ))
            }
            if (result.body != null) {
                selectedGoogleId = null
                current.value = EmailState()
                return
            }
            if (stamp != sessions.generation) return
            val error = result.error?.takeIf { result.status == 403 }
            val code = error?.code
            val account = credential.displayName?.takeIf { it.isNotBlank() } ?: "Tài khoản Google"
            current.value = when {
                code == "REGISTRATION_NOT_AVAILABLE" && before.googleName == null -> {
                    selectedGoogleId = credential.id
                    EmailState(googleName = account)
                }
                code == "NOTICE_ACCEPTANCE_REQUIRED" -> {
                    val version = error?.detail("current_notice_version")?.content
                    if (version == GOOGLE_NOTICE && !register) {
                        selectedGoogleId = credential.id
                        EmailState(googleName = account, needsNotice = true)
                    } else before.copy(error = "Hãy cập nhật APK từ người mời để đọc thông báo mới.")
                }
                code == "REGISTRATION_NOT_AVAILABLE" -> before.copy(error = "Hãy kiểm tra mã mời hoặc liên hệ người mời.")
                code == "ACCESS_NOT_AVAILABLE" -> before.copy(error = "Cần xác minh tài khoản. Hãy liên hệ người mời.")
                result.status == 409 -> before.copy(error = "Tên này đã có người dùng. Hãy chọn tên khác.")
                result.status == 429 -> before.copy(error = limited)
                else -> before.copy(error = retry)
            }
        } catch (_: GetCredentialCancellationException) {
            current.value = before.copy(error = null)
        } catch (_: NoCredentialException) {
            current.value = before.copy(error = "Chưa có tài khoản Google. Hãy thêm tài khoản trên thiết bị rồi thử lại.")
        } catch (_: GetCredentialException) {
            current.value = before.copy(error = "Không thể mở đăng nhập Google. Hãy kiểm tra dịch vụ Google Play.")
        } catch (_: GoogleIdTokenParsingException) {
            current.value = before.copy(error = retry)
        } catch (_: IOException) {
            current.value = before.copy(error = "Hãy kiểm tra kết nối và thử lại với Google.")
        } catch (_: IllegalArgumentException) {
            current.value = before.copy(error = retry)
        } finally {
            if (current.value.busy) current.value = before
        }
    }

    fun submit(
        email: String, password: String, invitation: String?, username: String,
        name: String, accepted: Boolean
    ) {
        val before = current.value
        val stamp = sessions.generation
        if (before.busy || sessions.signedIn.value != null || startup.value != 200) return
        val register = invitation != null
        val requireConsent = register || before.needsNotice
        if (requireConsent && !accepted) return
        val address = email.trim().lowercase()
        current.value = before.copy(busy = true, error = null)
        viewModelScope.launch {
            val ambiguous = if (register) "Chưa rõ kết quả đăng ký. Hãy thử đăng nhập." else
                "Chưa thể đăng nhập. Hãy kiểm tra kết nối và thử lại."
            try {
                val response = sessions.login(stamp, false, register) {
                    if (invitation != null) {
                        api.register(RegisterRequest(address, password, invitation, username, displayName(name), NOTICE))
                    } else {
                        api.login(LoginRequest(address, password, NOTICE.takeIf { requireConsent && accepted }))
                    }
                }
                if (response.body != null) {
                    current.value = EmailState()
                    return@launch
                }
                if (stamp != sessions.generation) return@launch
                val status = response.status
                val problem = response.error?.takeIf { status == 403 }
                val code = problem?.code
                if (code == "NOTICE_ACCEPTANCE_REQUIRED") {
                    val version = problem?.detail("current_notice_version")?.content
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
