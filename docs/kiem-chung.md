# Sổ kiểm chứng Zexen

## Ngày công 1 · Đầu vào triển khai

Ngày 27/12/2026, chủ dự án chốt phạm vi thử, thiết bị, kho backup và kênh hỗ trợ. [Backlog và tiêu chí](backlog.md) giữ đủ M1–M13, T01–T14 và G01–G10. **Đã chốt đầu vào Ngày 1.** Chưa cam kết hoàn thành trong 60 ngày công hay ấn định ngày mở demo. Chưa chạy ứng dụng.

### Môi trường và mã nguồn

| Đối tượng | Cách kiểm tra | Kết quả |
|---|---|---|
| Laptop | Windows CIM, thông tin CPU và dung lượng ổ đĩa | Latitude 5480, i5-6300U, RAM hệ thống 15,86 GiB, Windows 10 build 19045. Lúc 16 giờ 54, ổ hệ thống trống 10,4 GiB, ổ dự án 19,6 GiB. Build và test tự động chỉ chạy trên cloud. |
| Điện thoại nghiệm thu | Chủ dự án cung cấp, chưa kết nối ADB | Samsung Galaxy A15 4G (SM-A155), RAM 8 GB, trống khoảng 100 GB. Theo khai báo, máy chạy Android 17, tương ứng [API 37](https://developer.android.com/guide/topics/manifest/uses-sdk-element). Chip MediaTek Helio G99 theo [Samsung Việt Nam](https://news.samsung.com/vn/samsung-galaxy-a15-va-galaxy-a25-5g-ra-mat-voi-thiet-ke-vien-noi-key-island-moi-va-man-hinh-super-amoled-muot-ma). Chưa thử codec, chưa đo hiệu năng hoặc xác minh tương thích API 26. |
| Máy ảo hỗ trợ | Mobile Dev báo Pixel_4 đang chạy. ADB đọc thuộc tính hệ thống, MemTotal và dung lượng phân vùng dữ liệu | Android 10, API 29, x86_64, ranchu, RAM hệ thống 1,95 GiB, trống 1,71 GiB trên `/data`. Chủ dự án cho phép kiểm tra UI và luồng chức năng trên máy ảo. Đối chiếu UI cuối cùng, codec, upload, phát video và hiệu năng vẫn cần điện thoại thật. |
| Android | Đọc cấu hình có sẵn | Mẫu dùng minSdk 26 và targetSdk 36. C01 quy định targetSdk 35. Đối chiếu khi cấu hình Android, chưa sửa hoặc build. Chưa thử giải mã MP4/WebM SDR, xuất H.264 và AAC khi có tiếng. |
| Git | Trạng thái nhánh, chỉ mục và cây commit | Ban đầu `main` chưa có HEAD, 37 tệp Android đã stage và 3 tệp chưa theo dõi. Thư mục `android/` có trên máy nhưng chưa nằm trong commit. Không có bàn giao ngày trước. |
| Loại trừ | `git check-ignore --no-index` trên 7ee07e9 | 16 đường dẫn mẫu thuộc env, khóa, cấu hình cục bộ, build, backup và dump được bỏ qua. Hai mẫu env, Gradle wrapper JAR, SQL migration và tài liệu vẫn theo dõi được. Rà mẫu khóa và token bằng Git trên văn bản đã stage không thấy khớp. Phép rà không bao phủ nội dung nhị phân. |

Giữ quỹ 2–3 giờ/ngày công. Học và kiểm chứng API theo từng chức năng trong quỹ này. Các phần cần kiểm chứng trước khi chốt giờ gồm Compose và vòng đời player, Credential Manager và nonce, Media3 Transformer/Muxer 1.9.0, Go streaming có giới hạn, kiểm JWT/JWKS, RPC giao dịch, RLS và pgvector. Chưa tính tiết kiệm công từ mẫu Android.

### Tải dự kiến và quyền nội dung

**Kế hoạch đã chốt** gồm 10 người trên 18 tuổi tại Việt Nam, tham gia theo lời mời trong 3 tuần sau khi hoàn thiện. Dự kiến 5 lượt/người/ngày, tức 10 × 21 × 5 = 1.050 lượt. Chuẩn bị 50 clip, trung bình 15–20 giây và 3–5 MB sau xuất, tối đa 720p theo giới hạn cạnh của §2.3.3. Đây là dự báo, chưa có người tham gia hoặc số đo thực tế được xác nhận.

**Ba nguồn mẫu đã chọn** từ Wikimedia Commons. Mỗi trang ghi tác phẩm do người đăng tự tạo và cấp CC0 1.0 cho tệp. Thông số dưới đây lấy từ mục Original file của bản WebM. Các clip kiểm tra biên có thể khác mức trung bình của kho demo.

| Mục đích | Tác phẩm và tác giả | Thông số nguồn |
|---|---|---|
| Phong cảnh có đường âm thanh | [Tuyết rơi trên cây](https://commons.wikimedia.org/wiki/File:Snow_falls_on_evergreens_protected_by_a_rocky_outcrop.webm) · Extemporalist | 15 giây, 75,4 MB, 1920 × 1080, VP9/Opus |
| Vật thể chuyển động không tiếng | [Mặt Trăng xoay](https://commons.wikimedia.org/wiki/File:Moon_360_animation.webm) · Wikideas1 | 30 giây, 4 MB, 1920 × 1080, VP9, không liệt kê audio |
| Chuyển động gần giới hạn 60 giây | [Thác Mma Legage](https://commons.wikimedia.org/wiki/File:Mma_Legage_Waterfall_video.webm) · Kbmotswagole | 55 giây, 7,44 MB, 640 × 360, VP9/Opus |

Chưa tải hoặc đưa tệp vào Git. Trước khi dùng, xem và nghe trọn clip, kiểm quyền hình ảnh, ảnh thu nhỏ, âm thanh và người xuất hiện. Bỏ qua tệp nếu còn nghi vấn. Trên máy thật kiểm tra SDR, luồng âm thanh, byte thực, khả năng giải mã và xuất. Nguồn tối đa 100 MiB, bản xuất tối đa 50 MiB. Chưa có clip nào được duyệt cho kho demo 50 video. Chỉ dùng video tự quay hoặc có giấy phép phù hợp, lưu chứng từ riêng.

**Dự toán Cloudinary theo phụ lục I.1** cho một cửa sổ 30 ngày chứa 21 ngày sử dụng. Giả sử mỗi lượt tải trọn clip, cộng 30% cho tải trước và thử lại, một JPEG 0,1 MB mỗi clip và mỗi lượt. Không tạo thêm bản chuyển mã trên cloud.

| MB/clip sau xuất | Lưu trữ hiện tại (GB) | Truyền video và ảnh (GB) | Xử lý 50 cặp tệp (credit) | Tổng credit |
|---:|---:|---:|---:|---:|
| 3 | 0,155 | 4,200 | 0,100 | 4,455 |
| 5 | 0,255 | 6,930 | 0,100 | 7,285 |

Với S MB/clip, lưu trữ = 50 × (S + 0,1) / 1.000, truyền tải = 1.050 × (1,3 × S + 0,1) / 1.000, xử lý = 2 × 50 / 1.000. Chưa gồm avatar, tải lên lại, tối ưu mặc định, tài sản khác và truy cập ngoài ứng dụng. G05 còn mở đến khi đo byte thực và đối soát quota tài khoản theo cửa sổ trượt. Cảnh báo từ 60%, dừng theo C11 khi đạt 80% hoặc dự báo vượt 20 credit. Thiếu số đo thì chưa mở tải.

### Tài khoản và hạn mức

Số liệu đã lược định danh từ giao diện GitHub lúc 16 giờ 56 ngày 27/12/2026, giờ Việt Nam. Đã kiểm lại gói, quota và trạng thái thanh toán ngay trước khi tạo kho riêng. Chưa chạy workflow.

| Nguồn kiểm tra | Quan sát | Ảnh hưởng |
|---|---|---|
| GitHub, trang repo và thông tin quyền | Origin là repo cá nhân công khai, trống, nhánh mặc định `main`. Phiên Edge trùng chủ repo, có Settings. Tài khoản kết nối qua plugin khác chủ và chỉ có quyền đọc. | Không lưu backup hoặc gói phục hồi trong repo hay artifact công khai. Chưa kiểm quyền push qua Git. |
| Billing and licensing → Overview → Actions, kỳ 01–31/12/2026 | GitHub Pro đang giảm còn 0 USD/tháng. Compute dùng 0,02/18 USD, còn 17,98 USD dùng chung. Storage hiển thị 0/2 GB, có thể làm tròn. Actions dùng 0,21 USD, giảm 0,21 USD, phải trả 0 USD. | Không cộng trừ 0,21 USD lần nữa. Kiểm lại trước khi chạy, kể cả usage khác và khi ưu đãi thay đổi. |
| Payment information → Payment method | Giao diện báo chưa thêm phương thức thanh toán. | Không thêm thẻ, bật thanh toán hoặc dựa vào gia hạn có phí. |
| Nơi lưu riêng | Đã tạo kho backup riêng trên cùng tài khoản. GitHub hiển thị Private và Quick setup, kho trống. Giữ repo ứng dụng công khai. | Chỉ lưu bản sao mã hóa dưới dạng artifact riêng tư 7 ngày khi triển khai. Chưa tạo khóa, workflow hoặc bản sao, chưa thử phục hồi. |
| Render, Supabase và Cloudinary | Chưa cấp dịch vụ hay xác minh tài khoản, vùng, gói, thanh toán và hạn mức thực. | G02 chờ PoC. Chỉ dùng sau khi xác minh riêng từng dịch vụ. |

**Dự toán minh họa cho 30 ngày, chưa phải lịch chạy.** Theo [cách tính Actions](https://docs.github.com/en/billing/concepts/product-billing/github-actions) và [đơn giá runner](https://docs.github.com/en/billing/reference/actions-runner-pricing), runner Linux x64 tiêu chuẩn trên repo public không trừ compute. Nếu chạy trên repo private với SKU `actions_linux` 2 nhân, quy đổi 0,006 USD/phút từ hạn mức. [Người có quyền đọc repo có thể tải artifact](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/download-workflow-artifacts).

| Giả định | Phút | Hạn mức quy đổi nếu private |
|---|---:|---:|
| Android 100 lần × 15 phút | 1.500 | 9,00 USD |
| Backend 100 lần × 3 phút | 300 | 1,80 USD |
| Dự phòng chạy lại 10% hai nhóm trên | 180 | 1,08 USD |
| Backup riêng 30 lần × 3 phút | 90 | 0,54 USD |
| Tổng nếu toàn bộ private | 2.070 | 12,42 USD |

Theo phương án đã chọn, CI ứng dụng dùng runner tiêu chuẩn trên repo public. Job backup riêng dự kiến dùng 90 phút, tương đương 0,54 USD từ hạn mức cho 30 ngày. Đây là phần trừ vào hạn mức miễn phí, không cho phép chi thêm. Kiểm lại gói, phút làm tròn từng job, SKU, lỗi và usage chung trước khi chạy. Dừng nếu không đủ hạn mức hoặc phải thêm thẻ, bật thanh toán hay dùng thử có phí.

Giả sử giữ 3 APK × 25 MiB trong 168 giờ và mỗi ngày tạo một bản sao mã hóa 20 MiB giữ 7 ngày. Trong trạng thái ổn định có 75 + 140 = 215 MiB đồng thời. Ba APK dùng 12.600 MiB-giờ cho một đợt, 30 backup dùng 100.800 MiB-giờ tính hết thời hạn. Cộng thêm gói phục hồi độc lập, Packages và artifact khác, phân bổ theo giờ thực của từng kỳ. Chưa đo dung lượng nên chưa xác nhận đủ chỗ.

Backup hằng ngày chỉ trên cloud riêng, khóa giải mã tách biệt. Manifest gồm schema, quyền, dữ liệu, danh tính Auth, trạng thái tiếp nhận, phiên bản media, việc đang chờ và dấu xóa. Không mặc định có bản sao video. Gói phục hồi độc lập phải chứng minh các quyết định sau bản sao. G09 chờ thử khôi phục đầy đủ, mục tiêu mất tối đa 24 giờ dữ liệu chỉ khi đủ bằng chứng.

### Thông báo cho người thử · Bản nháp nội bộ

> Zexen dành cho người trên 18 tuổi được mời tại Việt Nam. Chúng tôi dùng thông tin đăng nhập và hồ sơ để quản lý tài khoản, dùng video, ảnh, chú thích, bình luận và tương tác để hiển thị nội dung, cá nhân hóa gợi ý và xử lý vi phạm.
>
> Chỉ đăng hình ảnh và âm thanh bạn được phép chia sẻ. Người có đường dẫn CDN công khai có thể tải hoặc chia sẻ tệp. Việc ẩn hay xóa không thu hồi ngay bản đã tải hoặc lưu trong bộ nhớ đệm.
>
> Sự kiện xem chi tiết được giữ 90 ngày hoặc xóa sớm khi xóa tài khoản. Sổ lượt xem theo ngày gắn với vòng đời tài khoản và video. Nhật ký quản trị đã lược thông tin nhạy cảm được giữ 90 ngày. Bản sao mã hóa được giữ tối đa 7 ngày. Dấu xóa tối thiểu được giữ ít nhất 30 ngày sau khi mọi bản sao có thể phục hồi hết hạn để tránh khôi phục nhầm dữ liệu.
>
> Để được hỗ trợ hoặc yêu cầu xóa tài khoản, hãy liên hệ riêng với quản trị viên qua cuộc trò chuyện Zalo cá nhân đã nhận lời mời. Không gửi mật khẩu hay mã đăng nhập. Quản trị viên sẽ xác minh yêu cầu và thông báo tiến độ. Việc xóa trên các dịch vụ có thể mất thêm thời gian.

Trước lời mời, xác nhận đầu mối và thử kênh riêng, điền nhà cung cấp và vùng thực, giới hạn của từng dịch vụ rồi chốt phiên bản thông báo. Dự kiến dùng Render, Supabase và Cloudinary. Hiển thị trước tiếp nhận và nhắc lại trước đăng. Máy chủ ghi phiên bản và thời điểm người dùng chủ động đồng ý.

Người phát triển trực hằng ngày qua Zalo cá nhân kể cả khi không có truy cập. Đối chiếu người yêu cầu qua kênh mời gốc, xác thực lại admin trong 5 phút, theo dõi mã thao tác xóa riêng. Phản hồi ở lần kiểm tiếp theo, mục tiêu khoảng 24 giờ nếu dịch vụ sẵn sàng. Phân biệt đã nhận, đang dọn và hoàn tất. Còn chờ qua lần kiểm tiếp theo thì báo lý do và tiến độ. Chưa có kênh đã thử thì không mời tester. Dự trù 21 × 10 phút = 3,5 giờ trực ngoài quỹ phát triển, cộng thời gian xử lý sự cố và yêu cầu. Đo lại khi vận hành thử.

### Bàn giao

- Ngày 2–3 dùng thông tin tài khoản trên để đối chiếu lại quyền CI và hạn mức. Mỗi lần chạy ghi giờ, commit, toolchain, gói/vùng, dữ liệu thử, bước chạy, kỳ đo, đơn vị, dự kiến, thực tế và lỗi đã lược thông tin riêng.
- Ngày 7–10 dùng ba nguồn đã chọn để kiểm trên Galaxy A15. Ngày 11/44 thay giả định dung lượng bằng số đo và cập nhật dự báo cho 1.050 lượt.
- Ngày 15 hoàn chỉnh thông báo và kiểm kênh Zalo riêng. Ngày 43 cần chứng minh backup hằng ngày, ngày 51–52 thử phục hồi theo C13.
