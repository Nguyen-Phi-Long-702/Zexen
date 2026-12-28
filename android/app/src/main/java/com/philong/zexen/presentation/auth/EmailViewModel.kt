package com.philong.zexen.presentation.auth

import androidx.credentials.exceptions.GetCredentialCancellationException
import androidx.credentials.exceptions.GetCredentialException
import androidx.credentials.exceptions.NoCredentialException
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import android.os.SystemClock
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.job
import com.philong.zexen.data.remote.api.retryAfter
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

internal const val UPDATE = "Hãy cập nhật APK từ người mời để đọc thông báo mới."

internal fun validEmail(input: String): Boolean {
    val parts = displayName(input).split('@')
    if (parts.size != 2) return false
    val labels = parts.last().split('.')
    return parts.first().split('.').all { it.matches(Regex("[\\p{L}\\p{N}!#$%&'*+/=?^_`{|}~-]+")) } &&
        labels.size >= 2 && labels.all {
            it.matches(Regex("[\\p{L}\\p{N}-]+")) && !it.startsWith('-') && !it.endsWith('-')
        }
}

internal fun validUsername(value: String) = value.matches(Regex("[A-Za-z0-9_]{3,20}"))

internal fun validName(value: String) = Normalizer.normalize(value, Normalizer.Form.NFC).points() <= 50 &&
    displayName(value).points() in 1..50 && '\u0000' !in value

internal fun noticeMatches(required: String?, available: String?) =
    !available.isNullOrBlank() && required == available

internal fun limited(wait: Long) = if (wait in 1..86400000)
    "Bạn đã thử quá nhiều lần. Hãy thử lại sau ${(wait + 999) / 1000} giây."
else "Bạn đã thử quá nhiều lần. Vui lòng thử lại sau."

internal fun String.points() = codePointCount(0, length)

internal fun displayName(value: String): String =
    Normalizer.normalize(value.trim(), Normalizer.Form.NFC)

data class EmailState(
    val busy: Boolean = false,
    val error: String? = null,
    val blocked: Boolean = false,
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
    internal val warm = WarmUp(health)
    internal val watches = com.philong.zexen.media.WatchSender(viewModelScope, sessions) { mediaClient }
    @Inject lateinit var mediaClient: okhttp3.OkHttpClient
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

    private var submitting: Job? = null

    fun cancelSubmit() {
        if (!current.value.busy) return
        val stamp = sessions.generation
        submitting?.cancel()
        submitting = null
        selectedGoogleId = null
        current.value = EmailState(error = "Đã hủy trên máy. Nếu vừa đăng ký, hãy thử đăng nhập để kiểm tra.")
        viewModelScope.launch { sessions.cancelLogin(stamp) }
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

    fun clearUsernameError() {
        if (current.value.error?.startsWith("Tên này") == true) current.value = current.value.copy(error = null)
    }

    fun clear() {
        if (!current.value.busy) {
            selectedGoogleId = null
            current.value = EmailState()
        }
    }

    internal suspend fun google(
        invitation: String?, username: String?, accepted: String?,
        select: suspend (String) -> GoogleChoice
    ) {
        val before = current.value
        val stamp = sessions.generation
        if (before.busy || before.blocked || sessions.signedIn.value != null || startup.value != 200) return
        if (before.needsNotice && before.googleName == null) return
        val register = before.googleName != null && !before.needsNotice
        val consent = register || before.needsNotice
        if (consent && !noticeMatches(accepted, packagedNotice)) return
        if (register && (invitation.isNullOrBlank() || !validUsername(username.orEmpty()))) return
        val job = currentCoroutineContext().job
        submitting = job
        current.value = before.copy(busy = true, error = null)
        val retry = "Chưa thể đăng nhập. Hãy chọn lại tài khoản Google."
        try {
            val start = SystemClock.elapsedRealtime()
            val response = api.challenge()
            job.ensureActive()
            if (stamp != sessions.generation) return
            val challenge = response.body()
            if (challenge == null || challenge.ttl != 600 || challenge.nonce.isBlank() || challenge.id.isBlank()) {
                response.problem()
                current.value = before.copy(error = if (response.code() == 429) limited(response.retryAfter()) else retry)
                return
            }
            val credential = select(nonceDigest(challenge.nonce))
            job.ensureActive()
            if (stamp != sessions.generation) return
            if (SystemClock.elapsedRealtime() - start >= challenge.ttl * 1000L) {
                current.value = before.copy(error = "Yêu cầu đã hết hạn. Hãy chọn lại tài khoản.")
                return
            }
            if (selectedGoogleId != null && selectedGoogleId != credential.id) {
                clearSelection("Hãy bắt đầu lại với tài khoản Google đã chọn.")
                return
            }
            val result = sessions.login(stamp, true, register) {
                api.google(GoogleRequest(
                    challenge.id, challenge.nonce, credential.idToken,
                    invitation.takeIf { register }, username.takeIf { register }, accepted.takeIf { consent }
                ))
            }
            job.ensureActive()
            if (result.body != null) {
                clearSelection()
                return
            }
            if (stamp != sessions.generation) return
            val error = result.error?.takeIf { result.status == 403 }
            val account = credential.displayName?.takeIf { it.isNotBlank() } ?: "Tài khoản Google"
            when {
                error?.code == "REGISTRATION_NOT_AVAILABLE" && before.googleName == null -> {
                    if (packagedNotice == null) clearSelection(UPDATE)
                    else {
                        selectedGoogleId = credential.id
                        current.value = EmailState(googleName = account)
                    }
                }
                error?.code == "NOTICE_ACCEPTANCE_REQUIRED" -> {
                    if (noticeMatches(error.detail("current_notice_version")?.content, packagedNotice) && !register) {
                        selectedGoogleId = credential.id
                        current.value = EmailState(googleName = account, needsNotice = true)
                    } else current.value = before.copy(blocked = true, error = UPDATE)
                }
                else -> current.value = before.copy(error = failure(result, register, retry))
            }
        } catch (_: GetCredentialCancellationException) {
            job.ensureActive()
            current.value = before.copy(error = null)
        } catch (_: NoCredentialException) {
            job.ensureActive()
            current.value = before.copy(error = "Chưa có tài khoản Google. Hãy thêm tài khoản trên thiết bị rồi thử lại.")
        } catch (_: GetCredentialException) {
            job.ensureActive()
            current.value = before.copy(error = "Không thể mở đăng nhập Google. Hãy kiểm tra dịch vụ Google Play.")
        } catch (_: GoogleIdTokenParsingException) {
            job.ensureActive()
            current.value = before.copy(error = retry)
        } catch (_: IOException) {
            job.ensureActive()
            current.value = before.copy(error = "Hãy kiểm tra kết nối và thử lại với Google.")
        } catch (_: IllegalArgumentException) {
            job.ensureActive()
            current.value = before.copy(error = retry)
        } finally {
            if (submitting === job) {
                submitting = null
                if (sessions.signedIn.value != null) clearSelection()
                else if (current.value.busy) current.value = before
            }
        }
    }

    private fun clearSelection(message: String? = null) {
        selectedGoogleId = null
        current.value = EmailState(error = message)
    }

    fun submit(
        email: String, password: String, invitation: String?, username: String,
        name: String, accepted: String?
    ) {
        val before = current.value
        val stamp = sessions.generation
        if (before.busy || before.blocked || sessions.signedIn.value != null || startup.value != 200) return
        val register = invitation != null
        val requireConsent = register || before.needsNotice
        if (requireConsent && !noticeMatches(accepted, packagedNotice)) return
        if (!validEmail(email) || password.points() < 8 || before.googleName != null) return
        if (register && (invitation.isNullOrBlank() || !validUsername(username) || !validName(name))) return
        val address = displayName(email).lowercase()
        current.value = before.copy(busy = true, error = null)
        submitting = viewModelScope.launch {
            val response = sessions.login(stamp, false, register) {
                if (invitation != null) {
                    api.register(RegisterRequest(address, password, invitation, username, displayName(name), requireNotNull(accepted)))
                } else {
                    api.login(LoginRequest(address, password, accepted.takeIf { requireConsent }))
                }
            }
            if (response.body != null) {
                clearSelection()
                return@launch
            }
            if (stamp != sessions.generation) return@launch
            val problem = response.error
            if (response.status == 403 && problem?.code == "NOTICE_ACCEPTANCE_REQUIRED") {
                val version = problem.detail("current_notice_version")?.content
                current.value = if (noticeMatches(version, packagedNotice) && !register) EmailState(needsNotice = true)
                else before.copy(blocked = true, error = UPDATE)
                return@launch
            }
            current.value = before.copy(error = failure(response, register, "Chưa thể đăng nhập. Hãy thử lại."))
        }
    }
}

private fun failure(result: com.philong.zexen.data.remote.api.Result<Unit>, register: Boolean, fallback: String): String =
    when {
        result.status == 429 -> limited(result.waitMs)
        register && result.status == 409 && result.error?.code == "USERNAME_UNAVAILABLE" ->
            "Tên này đã có người dùng. Hãy chọn tên khác."
        result.status == 422 -> "Kiểm tra lại thông tin đã nhập."
        result.status == 403 && result.error?.code == "REGISTRATION_NOT_AVAILABLE" ->
            "Không thể đăng ký. Hãy kiểm tra mã mời hoặc liên hệ người mời."
        result.status == 403 && result.error?.code == "ACCESS_NOT_AVAILABLE" ->
            "Cần xác minh tài khoản. Hãy liên hệ người mời."
        result.status == 401 -> "Chưa thể đăng nhập. Hãy kiểm tra thông tin và thử lại."
        register -> "Chưa rõ kết quả đăng ký. Hãy thử đăng nhập."
        result.status == 0 -> "Không có kết nối. Hãy kiểm tra mạng và thử lại."
        result.status == 408 -> "Đã hết thời gian chờ. Hãy thử lại."
        result.status == 503 -> "Dịch vụ chưa sẵn sàng. Hãy thử lại sau."
        else -> fallback
    }
