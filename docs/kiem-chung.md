# Sổ kiểm chứng Zexen

## Ngày công 1 · Đầu vào triển khai

Ghi nhận ngày 27/12/2026, giờ Việt Nam. **Còn chờ điện thoại thật, clip có quyền sử dụng và xác nhận tải dự kiến.** [Backlog và tiêu chí](backlog.md) giữ nguyên M1–M13. G01 là mục tiêu có điều kiện. Chưa có kết quả chạy ứng dụng.

### Môi trường và mã nguồn

| Đối tượng | Cách kiểm tra | Kết quả |
|---|---|---|
| Laptop | Windows CIM, thông tin CPU và dung lượng ổ đĩa | Latitude 5480, i5-6300U, RAM hệ thống 15,86 GiB, Windows 10 build 19045. Lúc 16 giờ 54, ổ hệ thống trống 10,4 GiB, ổ dự án 19,6 GiB. Chỉ dùng soạn thảo, rà soát và Git. |
| Điện thoại | Mobile Dev liệt kê thiết bị Android | Chưa thấy máy thật. Chỉ có máy ảo đang tắt, chưa khởi động. Còn thiếu model, API, RAM, SoC, dung lượng trống và codec đã thử. Chưa có bằng chứng tương thích API 26. |
| Android | Đọc cấu hình có sẵn | Mẫu dùng minSdk 26 và targetSdk 36. C01 quy định targetSdk 35. Đối chiếu khi cấu hình Android, chưa sửa hoặc build. Chưa thử giải mã MP4/WebM SDR, xuất H.264 và AAC khi có tiếng. |
| Git | Trạng thái nhánh, chỉ mục và cây commit | Ban đầu `main` chưa có HEAD, 37 tệp Android đã stage và 3 tệp chưa theo dõi. Thư mục `android/` có trên máy nhưng chưa nằm trong commit. Không có bàn giao ngày trước. |
| Loại trừ | `git check-ignore --no-index` trên 7ee07e9 | 16 đường dẫn mẫu thuộc env, khóa, cấu hình cục bộ, build, backup và dump được bỏ qua. Hai mẫu env, Gradle wrapper JAR, SQL migration và tài liệu vẫn theo dõi được. Rà mẫu khóa và token bằng Git trên văn bản đã stage không thấy khớp. Phép rà không bao phủ nội dung nhị phân. |

Chưa có tự đánh giá kinh nghiệm Kotlin, Go và SQL. Các phần cần kiểm chứng trước khi chốt giờ gồm Compose và vòng đời player, Credential Manager và nonce, Media3 Transformer/Muxer 1.9.0, Go streaming có giới hạn, kiểm JWT/JWKS, RPC giao dịch, RLS và pgvector. Chưa tính tiết kiệm công từ mẫu Android.

### Tải dự kiến và quyền nội dung

| Đầu vào | Đã biết | Còn thiếu |
|---|---|---|
| Người thử | Mục tiêu 10–20 người trên 18 tuổi ở Việt Nam, có lời mời | Số người tham gia thực, số tuần và lượt xem/người/ngày. Không suy số luồng đồng thời từ số tài khoản. |
| Kho video | Mục tiêu 50–100 clip sau khi hoàn thiện | Chưa có clip được xác nhận. Cần nguồn, quyền đăng và tạo ảnh thu nhỏ, quyền nhạc/âm thanh và sự đồng ý của người xuất hiện cho từng clip. Giữ chứng từ riêng. |
| Bộ thử đầu tiên | Cần 1–3 clip thư viện MP4/WebM SDR, mỗi clip trên 0 đến 60 giây, tối đa 100 MiB | Chưa chọn được tệp. Ưu tiên một clip tự quay có tiếng gốc, sau đó clip không tiếng và clip gần giới hạn nếu có. Ghi thời lượng và byte thực từng tệp, không đưa media vào Git. |

G05 còn mở. Với tải đều, số lượt trong cửa sổ đầu = số người × lượt/người/ngày × min(7 × số tuần, 30). Trượt cửa sổ theo ngày khi demo dài hơn. Đo byte tải thực mỗi lượt kể cả tải trước, cache và thử lại. Cộng ảnh, avatar, lưu trữ hiện hành, xử lý trong 30 ngày và lưu lượng ngoài ứng dụng. Theo C11, V cặp video và ảnh mới dùng 2 × V / 1.000 credit xử lý cơ sở. Đối chiếu tài khoản trước khi sử dụng. Cảnh báo từ 60%, dừng theo chính sách khi đạt 80% hoặc dự báo vượt 20 credit. Thiếu số đo thì chưa mở tải.

### Tài khoản và hạn mức

Ảnh chụp số liệu đã lược định danh từ giao diện GitHub, khoảng 16 giờ 56. Chỉ xem thông tin, chưa chạy workflow.

| Nguồn kiểm tra | Quan sát | Ảnh hưởng |
|---|---|---|
| GitHub, trang repo và thông tin quyền | Origin là repo cá nhân công khai, trống, nhánh mặc định `main`. Phiên Edge trùng chủ repo, có Settings. Tài khoản kết nối qua plugin khác chủ và chỉ có quyền đọc. | Không lưu backup hoặc gói phục hồi trong repo hay artifact công khai. Chưa kiểm quyền push qua Git. |
| Billing and licensing → Overview → Actions, kỳ 01–31/12/2026 | GitHub Pro đang giảm còn 0 USD/tháng. Compute dùng 0,02/18 USD, còn 17,98 USD dùng chung. Storage hiển thị 0/2 GB, có thể làm tròn. Actions dùng 0,21 USD, giảm 0,21 USD, phải trả 0 USD. | Không cộng trừ 0,21 USD lần nữa. Kiểm lại trước khi chạy, kể cả usage khác và khi ưu đãi thay đổi. |
| Payment information → Payment method | Giao diện báo chưa thêm phương thức thanh toán. | Không thêm thẻ, bật thanh toán hoặc dựa vào gia hạn có phí. |
| Nơi lưu riêng | Chưa xác nhận kho riêng được phép dùng. Artifact trên repo hiện tại không đáp ứng yêu cầu riêng tư. | Chờ xác minh quyền truy cập, dung lượng, thời hạn lưu và chi phí 0 VNĐ trên đích riêng. Chưa sao lưu, chưa thử phục hồi. |
| Render, Supabase và Cloudinary | Chưa cấp dịch vụ hay xác minh tài khoản, vùng, gói, thanh toán và hạn mức thực. | G02 chờ PoC. Chỉ dùng sau khi xác minh riêng từng dịch vụ. |

**Dự toán minh họa cho 30 ngày, chưa phải lịch chạy.** Theo [cách tính Actions](https://docs.github.com/en/billing/concepts/product-billing/github-actions) và [đơn giá runner](https://docs.github.com/en/billing/reference/actions-runner-pricing), runner Linux x64 tiêu chuẩn trên repo public không trừ compute. Nếu chạy trên repo private với SKU `actions_linux` 2 nhân, quy đổi 0,006 USD/phút từ hạn mức. [Người có quyền đọc repo có thể tải artifact](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/download-workflow-artifacts).

| Giả định | Phút | Hạn mức quy đổi nếu private |
|---|---:|---:|
| Android 100 lần × 15 phút | 1.500 | 9,00 USD |
| Backend 100 lần × 3 phút | 300 | 1,80 USD |
| Dự phòng chạy lại 10% hai nhóm trên | 180 | 1,08 USD |
| Backup riêng 30 lần × 3 phút | 90 | 0,54 USD |
| Tổng nếu toàn bộ private | 2.070 | 12,42 USD |

Với mã nguồn public như hiện tại và giả định có job backup ở repo private đủ điều kiện, phần compute dự kiến trừ 0,54 USD. Trường hợp toàn bộ private vượt mức tham chiếu Free 12 USD trong H.1. Không suy từ số dư cuối kỳ ra ngân sách kỳ tới. Thay giả định bằng phút làm tròn từng job, SKU thực, lần lỗi, usage chung và hạn mức còn lại trong cùng kỳ.

Giả sử giữ 3 APK × 25 MiB trong 168 giờ và mỗi ngày tạo một bản sao mã hóa 20 MiB giữ 7 ngày. Trong trạng thái ổn định có 75 + 140 = 215 MiB đồng thời. Ba APK dùng 12.600 MiB-giờ cho một đợt, 30 backup dùng 100.800 MiB-giờ tính hết thời hạn. Cộng thêm gói phục hồi độc lập, Packages và artifact khác, phân bổ theo giờ thực của từng kỳ. Chưa đo dung lượng nên chưa xác nhận đủ chỗ.

Backup hằng ngày chỉ trên cloud riêng, khóa giải mã tách biệt. Manifest gồm schema, quyền, dữ liệu, danh tính Auth, trạng thái tiếp nhận, phiên bản media, việc đang chờ và dấu xóa. Không mặc định có bản sao video. Gói phục hồi độc lập phải chứng minh các quyết định sau bản sao. G09 chờ thử khôi phục đầy đủ, mục tiêu mất tối đa 24 giờ dữ liệu chỉ khi đủ bằng chứng.

### Thông báo cho người thử · Bản nháp nội bộ

> Zexen dành cho người trên 18 tuổi được mời tại Việt Nam. Chúng tôi dùng thông tin đăng nhập và hồ sơ để quản lý tài khoản, dùng video, ảnh, chú thích, bình luận và tương tác để hiển thị nội dung, cá nhân hóa gợi ý và xử lý vi phạm.
>
> Chỉ đăng hình ảnh và âm thanh bạn được phép chia sẻ. Người có đường dẫn CDN công khai có thể tải hoặc chia sẻ tệp. Việc ẩn hay xóa không thu hồi ngay bản đã tải hoặc lưu trong bộ nhớ đệm.
>
> Sự kiện xem chi tiết được giữ 90 ngày hoặc xóa sớm khi xóa tài khoản. Sổ lượt xem theo ngày gắn với vòng đời tài khoản và video. Nhật ký quản trị đã lược thông tin nhạy cảm được giữ 90 ngày. Bản sao mã hóa được giữ tối đa 7 ngày. Dấu xóa tối thiểu được giữ ít nhất 30 ngày sau khi mọi bản sao có thể phục hồi hết hạn để tránh khôi phục nhầm dữ liệu.
>
> Để được hỗ trợ hoặc yêu cầu xóa tài khoản, hãy liên hệ riêng với quản trị viên qua kênh đã nhận lời mời. Không gửi mật khẩu hay mã đăng nhập. Quản trị viên sẽ xác minh yêu cầu và thông báo tiến độ. Việc xóa trên các dịch vụ có thể mất thêm thời gian.

Trước lời mời, xác nhận đầu mối và thử kênh riêng, điền nhà cung cấp và vùng thực, giới hạn của từng dịch vụ rồi chốt phiên bản thông báo. Dự kiến dùng Render, Supabase và Cloudinary. Hiển thị trước tiếp nhận và nhắc lại trước đăng. Máy chủ ghi phiên bản và thời điểm người dùng chủ động đồng ý.

Developer trực hằng ngày kể cả khi không có truy cập. Đối chiếu người yêu cầu qua kênh mời gốc, xác thực lại admin trong 5 phút, theo dõi mã thao tác xóa riêng. Phản hồi ở lần kiểm tiếp theo, mục tiêu khoảng 24 giờ nếu dịch vụ sẵn sàng. Phân biệt đã nhận, đang dọn và hoàn tất. Còn chờ qua lần kiểm tiếp theo thì báo lý do và tiến độ. Chưa có kênh đã thử thì không mời tester.

### Bàn giao còn chờ

- Ngày 2–3 cần số liệu tài khoản còn hiệu lực, quyền CI, quota và máy thật. Các lần chạy sau ghi giờ, commit, toolchain, gói/vùng, dữ liệu thử, bước chạy, kỳ đo, đơn vị, dự kiến, thực tế và lỗi đã lược thông tin riêng.
- Ngày 7–10 cần máy và clip được phép sử dụng. Ngày 11/44 cần số tuần, lượt xem, byte thực và dự báo quota. Giờ trực tính riêng bằng số tuần × số lần kiểm mỗi tuần × thời lượng đo mỗi lần, cộng giờ xử lý sự cố và yêu cầu.
- Ngày 15 cần hoàn chỉnh thông báo và kênh riêng. Chưa có đích backup phù hợp để xác nhận G09.
