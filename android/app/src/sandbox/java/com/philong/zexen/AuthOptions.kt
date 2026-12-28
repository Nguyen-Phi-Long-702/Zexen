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

internal val noticeParagraphs = listOf(
    "Chỉ dành cho người trên 18 tuổi được mời tại Việt Nam. Chỉ nhập dữ liệu giả. Bản thử này mô phỏng đăng nhập, không kết nối dịch vụ.",
    "Dự kiến Render và Supabase tại Singapore xử lý thông tin đăng nhập, hồ sơ và phiên tối đa 7 ngày. Google cung cấp mã định danh và email khi đăng nhập qua Google. Máy chủ ghi phiên bản và thời điểm đồng ý.",
    "Video, ảnh, chú thích, bình luận và tương tác dùng để hiển thị, gợi ý và xử lý vi phạm. Chỉ đăng nội dung và âm thanh bạn có quyền chia sẻ. Cần sự đồng ý của người xuất hiện.",
    "Tệp trên CDN công khai của Cloudinary có thể bị tải và chia sẻ. Ẩn hoặc xóa không thu hồi ngay bản đã tải hoặc lưu đệm. Vùng và giới hạn dịch vụ chưa chốt. Chưa mở đăng video.",
    "Giữ sự kiện xem chi tiết 90 ngày hoặc xóa sớm khi xóa tài khoản. Sổ lượt xem theo ngày gắn với tài khoản và video. Giữ nhật ký quản trị đã lược dữ liệu nhạy cảm 90 ngày, bản sao mã hóa tối đa 7 ngày và dấu xóa ít nhất 30 ngày sau khi mọi bản sao có thể phục hồi hết hạn. Xóa ở nhà cung cấp có thể mất thêm thời gian."
)
