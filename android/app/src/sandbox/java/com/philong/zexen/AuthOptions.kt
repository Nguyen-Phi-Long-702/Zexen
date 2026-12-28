package com.philong.zexen.presentation.auth

import android.app.Activity
import androidx.credentials.exceptions.GetCredentialCancellationException
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException

internal val packagedNotice: String? = "sandbox-v1"

internal suspend fun selectGoogleAccount(activity: Activity, digest: String): GoogleChoice =
    suspendCancellableCoroutine { pending ->
        val dialog = android.app.AlertDialog.Builder(activity)
            .setTitle("Chọn tài khoản · Mô phỏng")
            .setItems(arrayOf("Đã được mời", "Thành viên", "Thông báo mới", "Cần xác minh", "Phiên bản lạ")) { _, i ->
                pending.resume(GoogleChoice("user$i", "Tài khoản thử", "$i.$digest"))
            }
            .setNegativeButton("Hủy") { _, _ -> pending.resumeWithException(GetCredentialCancellationException()) }
            .setOnCancelListener { pending.resumeWithException(GetCredentialCancellationException()) }
            .show()
        pending.invokeOnCancellation { activity.runOnUiThread { dialog.dismiss() } }
    }
