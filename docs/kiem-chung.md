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

## Ngày công 2 · Cloud và khung backend

Ngày 27/12/2026, giờ Việt Nam. Đầu vào là `main` sạch tại `c5e75f3`, khớp GitHub. Đã triển khai backend và kết nối Supabase. Phần hạ tầng của G02 đã có bằng chứng cho phạm vi Ngày 2. Không mở API nghiệp vụ hoặc nhận dữ liệu người dùng.

### Mã nguồn và kiểm tra trên cloud

- [Kiểm tra đầu vào](../backend/internal/middleware/input_test.go) và [giới hạn tốc độ](../backend/internal/middleware/limit_test.go) dùng DTO giả và đồng hồ điều khiển được. Đã kiểm tra key trùng, sai hoa thường, trường lồng, JSON dư, Unicode lỗi, NFC, độ sâu 8, body 65.536 byte, query 4.096 byte, cursor 2.048 byte, header 16.384 byte và phía vượt giới hạn. Kiểm tra burst, sát biên và đúng biên một phút, cạnh tranh, nhiều khóa, trọng số và trần 4.096 khóa. Bộ đếm trong RAM mất khi khởi động lại.
- [Kiểm tra API](../backend/cmd/api/main_test.go) dùng HTTP giả lập Supabase. Một RPC trả policy đóng và lease 60 giây cho kết quả ready 200. Thiếu khóa, lỗi HTTP, redirect, lỗi kết nối, JSON sai, phản hồi quá 2 MiB và timeout 3 giây trả 503. Kiểm tra no-store, request ID và không trả dữ liệu lỗi riêng. [Kiểm tra kết nối](../backend/cmd/api/transport_test.go) trên Go thật cho thấy parser trả 431 dạng text, header dở bị đóng, JSON hợp lệ trả 204, JSON chậm trả 408 và multipart kéo dài 11 giây trả 204. Chỉ một lần ghi vào bộ đếm giả. Chưa đối chiếu DB hay upload media thật.
- [Workflow](../.github/workflows/backend.yml) chạy trên runner chuẩn Ubuntu 24.04 x64, checkout 6.0.2, setup-go 6.3.0, golangci-lint-action 9.2.0 khóa theo SHA, golangci-lint 2.5.0, [Go 1.24.13](../backend/go.mod), CGO bật, GOTOOLCHAIN=local, không cache hoặc tải artifact lên. Chưa sử dụng SDK JWT hay Cloudinary. Go 1.24 đã ngoài vòng hỗ trợ. Rủi ro [vòng đời Go](https://go.dev/doc/devel/release) và [jwx v2 không còn được bảo trì](https://github.com/lestrrat-go/jwx/blob/develop/v4/SECURITY.md) cần quyết định trước G10.

| Commit và log Actions | Thời gian theo log / phút làm tròn | Kết quả |
|---|---|---|
| [62cde79](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52095413069) | 28 giây / 1 | Lint phát hiện hai lỗi Close và Decode(nil). Các bước sau bị bỏ qua. |
| [cd57caf](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52095541328) | 69 giây / 2 | Sau sửa, verify, lint, vet, 10 test với race và build đạt. Riêng build mất 10,334 giây. |
| [16f6df6](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52096517984/job/161087307452) | 77 giây / 2 | Lặp lại đạt, lint 0 lỗi, 10/10 test với race, build 11,585 giây, module không trôi. Binary thiếu DB vẫn trả health 200 và ready 503. |

Trên runner, từ lệnh chạy binary tới phản hồi health đầu tiên là 9,520 ms, gồm cả chi phí gọi công cụ đo. Lần gọi tiếp theo mất 0,376 ms. Số liệu dưới đây lấy từ binary, tách khỏi tiến trình chạy test với race. Startup đo từ đầu main đến khi lắng nghe. Cận trên p95 là bucket của histogram độ trễ lập lịch từ khi process bắt đầu, số mẫu nhỏ.

| Môi trường | Startup / xử lý health (µs) | RSS / HeapAlloc / HeapInuse / StackInuse (byte) | NumGC / PauseTotalNs | Goroutine | Cận trên p95 (µs) / số mẫu |
|---|---|---|---|---|---|
| Actions | 371 / 33 | 11.313.152 / 757.328 / 1.343.488 / 360.448 | 0 / 0 | 3 | 81,92 / 8 |
| Render | 480 / 47 | 11.055.104 / 798.056 / 1.400.832 / 360.448 | 0 / 0 | 3 | 10,24 / 5 |

### Triển khai và bàn giao

- Ba lần CI backend dùng runner Linux tiêu chuẩn trên repo công khai. Không tạo artifact. Thời gian lấy theo log job, chưa phải số phút ghi nhận trên hóa đơn.
- Bản `16f6df6` chạy trên Render Free Singapore. Từ 17:44:44 tới 17:45:54 mất 70 giây. Lệnh [sh render-build.sh](../backend/render-build.sh) chạy từ 17:44:49, báo build thành công 17:45:30, gồm tải compiler khoảng 11 giây. Host có Go 1.27.5, compiler được chọn, binary và runtime đều là Go 1.24.13. Start `./bin/api` lắng nghe `0.0.0.0:$PORT`. Phép đo này tính từ lúc bắt đầu triển khai.
- Đã chọn [After CI Checks Pass](https://render.com/docs/deploys) trên `main`, root `backend`. Render tính cả neutral/skipped là đạt. Lần đầu là First Deploy sau khi xác minh CI, chưa chứng minh trigger tự động bằng một thay đổi backend tiếp theo.
- Render nhóm dịch vụ hiện có trong `zexen-backend / Production`. Base URL cho Ngày 3–6 là `https://zexen.onrender.com/api/v1`. Trước khi cấu hình, Edge đọc [health](https://zexen.onrender.com/api/v1/health) trả `{"status":"ok"}` và [ready](https://zexen.onrender.com/api/v1/ready) trả `SERVICE_UNAVAILABLE` có request ID, không thấy SQL hay khóa. Actions xác nhận mã 503 khi thiếu cấu hình.
- Đã chạy [migration](../backend/migrations/001_runtime_policy.sql) trên Supabase Free Singapore. SQL Editor trả 12 dòng kiểm chứng. Schema `extensions` có `vector 0.8.2` và `pg_trgm 1.6`. Kiểm tra `l2_normalize(vector)` trong transaction đạt. Phiên SQL dùng `public, extensions`. RPC dùng `search_path=""`, `prosecdef=false`. Kiểm tra ACL của PUBLIC và `has_function_privilege` cho thấy PUBLIC, anon và authenticated không có EXECUTE, service_role có EXECUTE.
- [Mẫu môi trường](../backend/.env.example) chỉ có PORT và biến mẫu. Render cấp PORT. Đã đặt SUPABASE_URL và SUPABASE_SECRET_KEY riêng cho Web Service. Lần triển khai lại bản `16f6df6` sau cập nhật môi trường chuyển sang Live lúc 18:10:59. Edge đọc health trả `ok`, ready trả `ready` với `version=unreviewed`, `upload_allowed=false`, `playback_allowed=false` và `lease_ttl_seconds=60`, khớp cả bốn trường SQL. Bộ giới hạn dùng địa chỉ kết nối, bỏ qua header IP do client gửi. Nhiều người sau cùng proxy có thể dùng chung bộ đếm.

### Kiểm tra HTTPS trên dịch vụ thật

[Workflow](../.github/workflows/render.yml) tại `c64d538` gọi bản Render `16f6df6` từ Ubuntu 24.04, không truyền khóa. [Lần chạy lúc 18:14](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52100091325/job/161098754710) mất khoảng 4 giây. Health trả 200 trong 0,275 giây và ready trả 200 trong 1,372 giây. Cả hai có `Cache-Control: no-store` và JSON khớp toàn bộ giá trị mong đợi. Qua HTTP/1.1 trên TLS với giá trị X-Test dài 16.385 và 22.000 byte, cả hai trả 431 kèm JSON VALIDATION_ERROR. Riêng kết nối trực tiếp đến parser Go trên runner ở 22.000 byte trả 431 dạng text. Chưa thử gửi header dở qua proxy công khai.

[Lần chạy lúc 18:31](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52102050215/job/161105055527) tại `ce42735` mất khoảng 18 giây. Sau hơn 17 phút giữa hai đợt kiểm tra, health mất 13,582 giây và ready tiếp theo mất 1,235 giây, đều trả 200 và no-store. Đây là một mẫu đo từ runner sau thời gian nghỉ, gồm cả mạng. Chưa có log xác nhận thời điểm Render ngủ. Hai cỡ header đều trả 431. Với 16.385 byte, job còn kiểm tra mã lỗi và request ID khác rỗng.

### Hạn mức bàn giao cho Ngày 10

Đã đối chiếu dashboard trước khi dùng. GitHub Actions, Render và Supabase chạy trong gói miễn phí mà không cần thêm thẻ. Không bật thanh toán hay dùng thử trả phí. Các số dưới đây là trần của gói. Cần đọc lại phần còn lại theo kỳ và mức dùng chung trước khi tính ngân sách G05.

- [Render Free](https://render.com/docs/free) trên Hobby có 512 MB RAM, 750 giờ dịch vụ miễn phí mỗi tháng cho workspace, [500 phút pipeline](https://render.com/docs/build-pipeline) và [5 GB outbound](https://render.com/docs/outbound-bandwidth). Nhiều dịch vụ cùng chia sẻ hạn mức.
- [Supabase Free](https://supabase.com/pricing) có 500 MB DB mỗi dự án, 5 GB egress và 5 GB cached egress. [Số dự án miễn phí](https://supabase.com/docs/guides/platform/billing-on-supabase) tính theo vai trò quản trị.
- Cloudinary có môi trường Image and Video Free đang hoạt động, hạn mức [25 credits](https://cloudinary.com/documentation/billing_and_plans) dùng chung cho lưu trữ, truyền tải và chuyển đổi trong 30 ngày. Bằng chứng không thẻ và không bật thanh toán do chủ tài khoản xác nhận. Trang Billing không hiển thị trường này. Theo [tài liệu vùng](https://cloudinary.com/documentation/image_upload_api_reference), mặc định là Mỹ và tùy chọn EU/AP dành cho Enterprise. Đây là suy luận theo gói, giao diện chưa ghi vùng riêng. Chưa gọi API media.

## Ngày công 3 · Android và danh tính APK

Ngày 27/12/2026, giờ Việt Nam. Bắt đầu từ `ed32f3d` trên `main`, cây làm việc và chỉ mục sạch, trùng GitHub. Bản mẫu có sẵn dùng target 36. [Cấu hình ứng dụng](../android/app/build.gradle.kts) giữ `com.philong.zexen`, min 26, đặt lại target 35, compile 36, Build Tools 36.0.0, versionCode 1 và versionName 1.0.

### Phạm vi và cách kiểm

- [Điều hướng](../android/app/src/main/java/com/philong/zexen/presentation/navigation/ZexenNavigation.kt) dùng Compose và route tuần tự hóa. Đối chiếu mã HTML, CSS và SVG ở trạng thái Khởi động của bản gốc ngoài repo. Logo 82 dp, khoảng cách 16 dp, chữ 44 sp, liên kết 15 sp và [Material Symbols Rounded](https://github.com/google/material-design-icons/blob/master/symbols/web/chevron_right/materialsymbolsrounded/chevron_right_24px.svg) 17 dp. Đích Đăng nhập chỉ có tiêu đề. Chưa triển khai biểu mẫu, đăng nhập hoặc tiếp nhận người dùng.
- [Kiểm thử mạng](../android/app/src/test/java/com/philong/zexen/NetworkModuleTest.kt) dùng interceptor giả của OkHttp để kiểm phương thức, đường dẫn HTTPS, giải mã JSON và cấu hình không tự retry hoặc chuyển hướng. Không gọi Render. [Mẫu Media3](../android/app/src/test/java/com/philong/zexen/Media3Api.kt) chỉ kiểm biên dịch Transformer H.264/AAC, InAppMp4Muxer.Factory, preload và ExoPlayer. Chưa xuất tệp, phát video hay đo fast-start.
- [Quy trình Android](../.github/workflows/android.yml) chạy trên Ubuntu 24.04 x64 tiêu chuẩn. PR chỉ có quyền đọc mã nguồn, không tham chiếu khóa trong job kiểm tra. Đánh giá bằng rà workflow và quyền ghi trong log push. Chưa thực nghiệm PR từ fork.
- GitHub Pro hiển thị 0 USD/tháng, chưa thêm phương thức thanh toán. Lúc 20 giờ 21, compute đã dùng 0,02/18 USD, storage hiển thị 0/2 GB, chi phí Actions 0,25 USD được giảm hết. Đây là số trước lượt chạy Android, có thể đã làm tròn. [Runner tiêu chuẩn của repo công khai](https://docs.github.com/en/billing/concepts/product-billing/github-actions) thuộc diện miễn phí. Số giây dưới đây lấy từ mốc đầu và cuối log, phút làm tròn từng job để dự trù.

### Các lượt kiểm tra trên cloud

| Commit và log | Giây / phút | Kết quả |
|---|---:|---|
| [a78bf4d](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52115873563) | 3,35 / 1 | setup-java không khớp định danh bản LTS. |
| [4da3f18](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52115978782) | 7,65 / 1 | JDK và checksum JAR đúng. Runner thiếu sdkmanager trong PATH. |
| [5dd7677](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52116089578) | 222,66 / 4 | Lỗi compileDebugUnitTestKotlin do preload trả null. Đã sửa theo [API 1.9.0](https://github.com/androidx/media/blob/1.9.0/libraries/exoplayer/src/main/java/androidx/media3/exoplayer/source/preload/DefaultPreloadManager.java). |
| [e564a8d](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52116661579) | 303,39 / 6 | Không cache. Gradle 204,958 giây gồm lint, unit 1/1, release và tạo lockfile. Debug riêng 72 giây theo Gradle. |
| [d0cc82f](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52118026568) | 178,08 / 3 | Build sạch với lockfile đã commit, không ghi lại. Gradle 159,715 giây, lint, unit 1/1 và manifest release đạt. |
| [7feeab3](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52118645332) | 228,29 / 4 | Khôi phục cache phụ thuộc 548.935.621 byte, Gradle 145,620 giây, lint, unit 1/1 và manifest release đạt. Debug riêng 58 giây theo Gradle. Không chạy ký demo. |
| [8f0ae05](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52124963546) | 196,88 / 4 | Khôi phục cùng cache, Gradle 176,908 giây, lint, unit 1/1 và manifest release đạt. SHA-256 release chưa ký trùng với 7feeab3. Đã bỏ xuất debug tự động. Bước chuyển APK và job ký đều được bỏ qua trên push. |

Bảy lượt tương ứng 23 phút làm tròn. Hai bản d0cc82f và 7feeab3 dùng cùng lockfile, khác mã giao diện và một bước kiểm SDK. Không suy ra mức tiết kiệm cố định. Hai ZIP debug 16.356.758 và 16.356.880 byte, thời hạn một ngày, tối đa khoảng 0,73 GiB-giờ nếu tồn tại trọn 24 giờ. Cache tính riêng. Trước lượt cuối, Billing Overview vẫn hiển thị compute 0,02/18 USD và storage 0/2 GB. Đối soát lại quota trước lượt chạy mới.

Đã kiểm trên runner với Temurin 21.0.10+7-LTS, command-line tools 12.0, platform 36 revision 2, [Gradle 9.3.1](../android/gradle/wrapper/gradle-wrapper.properties), [AGP 9.1.1, Kotlin tích hợp và plugin Compose/Serialization 2.2.10, Compose BOM 2025.12.00, KSP 2.3.6, Hilt 2.59.2](../android/gradle/libs.versions.toml). [Lockfile](../android/app/gradle.lockfile) có 189 mục trên các cấu hình compile/runtime đã giải quyết, gồm Kotlin stdlib 2.2.20 và 11 artifact Media3 1.9.0. SHA-256 của JAR ban đầu khác [checksum wrapper 9.3.1](https://services.gradle.org/distributions/gradle-9.3.1-wrapper.jar.sha256). Đã thay bằng JAR chính thức và kiểm SHA trên CI.

### APK và giao diện

| Commit | SHA-256 của APK debug | SHA-1 chứng thư debug |
|---|---|---|
| e564a8d | `a6437048500300bcadb351cb56057d414be944d65319bd185b2ce19189286f21` | `f0b4fbbd0b5280f2a5a53845a96ff09a90f4e776` |
| 7feeab3 | `25896a2decb177ab2739e59e2d6d7d46119e8e5a39d6592e6fdcdf9eda9dc31d` | `a912340f4ac272e2535cb0f44d8dbfb7c63c0bcd` |

Mỗi APK debug 17.104.509 byte. Đã kiểm SHA-256 cả ZIP và APK trước cài. Bản release chưa ký tại `7feeab3` có SHA-256 `26a9776e8769bda99c344aee0b17eacb0a02c99eda02df6bebda6240cbc7983f`. apkanalyzer xác nhận package, versionCode 1, versionName 1.0, min 26, target 35 và debuggable=false trên release. Không dùng chứng thư debug cho OAuth.

Trên máy ảo Pixel 4 API 29 được chủ dự án chọn, hệ thống báo versionCode 1, versionName 1.0, min 26, target 35. Không có sẵn ứng dụng trước khi cài. Tại `e564a8d`, nhấn Bắt đầu chuyển đến Đăng nhập, Back quay về. [Ảnh trước sửa](android/dang-nhap-truoc.png) cho thấy vùng nền trắng chỉ phủ quanh tiêu đề. Đã đặt Surface phủ toàn màn hình, gỡ bản debug cũ theo xác nhận rồi cài mới `7feeab3` do khác chứng thư. Đã kiểm lại [Khởi động](android/khoi-dong.png) → [Đăng nhập](android/dang-nhap.png) → [Back](android/quay-lai.png), không còn hai mảng nền. Các ảnh chụp được thu ở tỉ lệ 40%. Chưa kiểm cài đè, API 26, máy thật hoặc đăng nhập. Trình duyệt chặn mở trực tiếp HTML cục bộ, nên phần đối chiếu demo chỉ dựa trên mã nguồn gốc.

Trên bản debug, lệnh đổi giao diện được công cụ thiết bị tiếp nhận nhưng hệ thống vẫn báo `night=no`, `mNightModeLocked=true` và cấu hình `notnight`. Khi mở lại ứng dụng có lần ADB chờ quá hạn, màn hình khởi động hiện lại sau đó. Không dùng lần chạy này làm số đo hiệu năng.

### Chứng thư, OAuth và bàn giao

Đã tạo dự án Google Cloud riêng sau khi xác nhận còn 8 suất. Trang Billing xác nhận dự án không liên kết tài khoản thanh toán. Không kích hoạt dùng thử. Google Auth Platform hiển thị ứng dụng External ở chế độ Testing, 0/100 người thử và client Zexen Web loại Web application. Data Access báo đã lưu đúng `openid`, `userinfo.email` và `userinfo.profile`. Hai nhóm quyền nhạy cảm và hạn chế trống. Chưa thêm người thử theo [ngoại lệ của Google cho ba quyền cơ bản](https://support.google.com/cloud/answer/15549945).

Supabase Free hiển thị 0/50.000 MAU và 0,05/5 GB egress trước khi cấu hình. Đã lưu Web client làm audience trong [Google provider](https://supabase.com/docs/guides/auth/social-sign-in/auth-google). Sau khi tải lại Sign In / Providers, Google hiển thị ENABLED. Không bật bỏ qua nonce hay cho phép thiếu email. Luồng dự kiến trao đổi ID token native, chưa đăng ký callback trình duyệt. Chưa kiểm đăng nhập, nonce hoặc phiên thật.

### Ký và cài APK demo

- Trước khi tạo chứng thư, GitHub Pro hiển thị compute đã dùng 0,02/18 USD, storage 0/2 GB, phần giảm trừ bằng toàn bộ 0,39 USD đã ghi nhận. Kho Private chạy workflow quản trị `dd82d59` lần 1, attempt 1 trên main, job thành công trong 15 giây. Artifact riêng 4.576 byte hết hạn ngày 03/01/2027. Đã đối chiếu SHA-256 của ZIP và chứng thư, lưu bản PKCS12 mã hóa ngoài Git và tách mật khẩu khỏi bản sao. Đã thu hồi secret tạm ở kho Private sau khi ký thành công.
- Môi trường `android-signing` của kho ứng dụng chỉ cho nhánh `main`. Đã kiểm tra quy tắc qua GitHub API, hai secret ký và biến SHA-1 công khai. Job ký không checkout, chỉ nhận APK từ job kiểm tra cùng lượt thủ công với SHA đã duyệt.
- [Lượt ký tại 7f3b920](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52127473169) dùng cache 548.935.621 byte. Job kiểm tra 173,72 giây, Gradle 149,944 giây, lint và unit 1/1 đạt. Release chưa ký trùng SHA-256 với `7feeab3`. Job ký 8,07 giây, apksigner xác nhận v2 và v3. Hai job làm tròn thành 4 phút trên runner tiêu chuẩn công khai.
- ZIP trung gian 11.414.591 byte trong một ngày. [ZIP chứa APK ký](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52127473169/artifacts/17983990180) 11.456.303 byte trong bảy ngày, hết hạn lúc 22 giờ 09 ngày 03/01/2027, giờ Việt Nam. Cùng ZIP riêng, ba artifact mới tối đa khoảng 2,05 GiB-giờ theo thời hạn. Không tính cache trong số này.

| Thuộc tính | Giá trị |
|---|---|
| APK | `Zexen.apk`, 12.153.633 byte, tạo ngày 27/12/2026 |
| Package và phiên bản | `com.philong.zexen`, versionCode 1, versionName 1.0, min 26, target 35, không debug |
| SHA-256 ZIP ký | `b083f4ac19db0ea8ff02530ee28e15fbf8fe03b03550c2091edc1dd4783c58ce` |
| SHA-256 APK ký | `ddbb9d997cc14dcec9bea99a5a0b42b6992b4a9ae01e265ddf9583de6493ff6a` |
| SHA-1 chứng thư | `1D:DD:04:6A:5A:0C:CE:7B:01:26:7D:6B:39:74:6D:0A:16:70:64:3F` |
| SHA-256 chứng thư | `03b964ae8a4d2b0a54dcab32e36b1c98bc5b505072e28fcf9129d960f75a0513` |

Google Auth Platform báo tạo thành công Zexen Android. Mở lại trang Client ID for Android và đối chiếu package, SHA-1 với bảng trên. Cả hai khớp. Chứng thư của APK ký cũng khớp SHA-1 và SHA-256 từ job quản trị.

Đã kiểm SHA-256 của ZIP, APK và bản debug hiện có trên Pixel 4 API 29 trước khi thay bản debug. Sau khi cài mới, SHA-256 của `base.apk` trên máy ảo trùng với APK ký. Package Manager xác nhận phiên bản và không có cờ DEBUGGABLE. Ở cả hai chế độ, nhấn Bắt đầu mở Đăng nhập và Back trở về Khởi động. Kiểm tra tối bằng công tắc Dark theme trong Display, xác nhận `night=yes`. [Khởi động tối](android/khoi-dong-toi.png) và [Đăng nhập tối](android/dang-nhap-toi.png) có nền tối, chữ sáng. Biểu tượng thanh trạng thái vẫn đen và đồng hồ đứng ở 8 giờ 57. Màn Display của Android cũng gặp vấn đề tương phản này. Chưa xác định nguyên nhân. Đã trả hệ thống về sáng, xác nhận `night=no`, `notnight` và ứng dụng ở màn Khởi động.

**Chưa đủ bằng chứng nghiệm thu Ngày 3 trên điện thoại thật.** Có thể bàn giao APK ký và cấu hình OAuth cho Ngày 5–7, tổ hợp công cụ và số đo cho Ngày 11/48. Chưa kiểm đăng nhập, cài đè phiên bản trước, PR từ fork hay tương phản thanh trạng thái trên máy thật. T14, G02 và G10 còn mở.

## Ngày công 4 · Schema và quyền xác thực

Ngày 27/12/2026, giờ Việt Nam. Đầu vào là `main` sạch tại `1726218`, đã có migration 001. Ngày 3 chưa có bằng chứng trên điện thoại thật. Phần DB dùng đầu vào Ngày 2. Không mở tester.

### Môi trường và điều kiện chạy

- Supabase Free báo 2/2 dự án, DB 27/500 MB, egress 0,05/5 GB và 0/50.000 MAU trước kiểm thử. Chủ dự án duyệt dùng Zexen tạm cho PoC. SQL Editor đếm 0 người dùng Auth, 0 identity và 0 bảng public. Backend chỉ có health và ready, đọc policy đóng. Không có extension pg_graphql. Không thay đổi dự án khác.
- Dashboard lưu Confirm Email OFF và thời hạn access token 900 giây. Auth API trả `mailer_autoconfirm=true`, đăng nhập bằng mật khẩu cho hai principal tạm đều trả 200 và `expires_in=900`. Email vẫn chưa chứng minh quyền sở hữu.
- GitHub Pro trước lượt chạy hiển thị compute 0,03/18 USD, storage 0/2 GB, phí Actions phải trả 0 USD và chưa thêm phương thức thanh toán. Kho Private, workflow thủ công `d16000c`, lượt `52136372989` thành công từ 23 giờ 17 phút 40 đến 23 giờ 18 phút 11. Runner Ubuntu 24.04 tiêu chuẩn, không checkout hay tạo artifact. Ba secret tạm đã gỡ, kiểm đếm lại bằng API còn 0. Không push kho ứng dụng hay triển khai Render.

### Kết quả T01, T10 và T12 trong phạm vi PoC

| Phép kiểm | Kết quả quan sát |
|---|---|
| [Schema](../backend/migrations/002_auth.sql) và [RPC](../backend/migrations/003_auth_rpc.sql) tại `b0d7204` | PostgreSQL 17.12, SQL Editor vai trò postgres, chạy lần đầu trên schema ứng dụng trống sau 001. Có 6 bảng bật RLS và 6 hàm invoker gồm cả policy. Upload và playback vẫn false. |
| [Phân quyền và giao dịch](../backend/tests/auth.sql) | Kiểm ACL trên 6 bảng, 6 hàm và bảng, sequence, hàm tạo mới cùng vai trò. service_role thực hiện admission, mở phiên 168 giờ và xử lý challenge. Không có quyền ghi role hoặc kéo dài phiên. Hai principal SQL giả, B chỉ được postgres gán admin trong giao dịch rollback. |
| Fixture SQL | Chặn sai email giới hạn, claim trùng, dùng lại lời mời, username khác hoa thường, trùng subject hoặc session, FK phiên chéo, sai provider, thiếu acceptance, user bị ban, nonce sai và replay. Sau lỗi không còn admission dở hay invite bị consume. Fresh login đúng version cập nhật acceptance. EMAIL và GOOGLE ở đây dùng subject giả. |
| Auth và PostgREST thật | Auth Admin đọc đúng một identity email cho mỗi tài khoản tạm. JWT A gọi Auth trả đúng A. Mỗi client thử đọc 6 bảng, tạo user B, đổi role A và gọi 3 RPC gồm mở phiên cho B. Anon bị chặn 11/11 bằng HTTP 401, JWT A 11/11 bằng HTTP 403, tất cả có mã SQL `42501`. service_role đọc 6 bảng trước và sau, gọi policy và nhận false khi consume challenge không tồn tại. Không có thay đổi dữ liệu ứng dụng. |
| Dọn fixture | Workflow xóa đúng 2/2 principal vừa tạo. Truy vấn độc lập sau đó đếm 0 dòng ở auth.users, auth.identities, auth.sessions, auth.refresh_tokens, public.users, app_sessions, auth_invitations và app_auth_challenges. |

### Bàn giao và giới hạn

- Ngày 5–6 dùng SHA-256 hex chữ thường cho mã mời và nonce. `claim_invitation` trả mốc hết hạn tối đa 2 phút, giới hạn bởi hạn lời mời. Truyền nguyên mốc này cho `admit_user`. Nếu Auth lỗi, chỉ claim lại sau khi hết hạn và đã đối soát principal. Không giữ transaction khi gọi Auth. `admit_user` ghi user, profile, binding, consume invite và mở phiên cùng giao dịch. `open_app_session` dành cho fresh login. Backend phải tự xác minh nguồn gốc account, toàn bộ identity, JWT, session ID và version notice hiện hành. EMAIL lấy ID identity bất biến, GOOGLE lấy sub đã xác minh. Chưa kiểm guard Go, đăng nhập Google thật hay hai yêu cầu đồng thời.
- [Thử phục hồi](../backend/tests/auth_restore.sql) tại `9617af9` đọc một principal và email identity giả vào bộ nhớ PostgreSQL, hoàn tác lần tạo đầu, nhập lại đúng user ID, identity ID, provider và provider ID. Không tạo session hoặc refresh token. Chỉ chứng minh quyền đọc và ghi với postgres trong cùng DB. Chưa chứng minh bản export mã hóa, credential đăng nhập hay import sang dự án biệt lập.
- Ngày 11 cần chứng minh phục hồi liên dự án hoặc nhánh cấp lại có kiểm soát. Giữ maintenance và dừng worker, đối soát từng subject cũ với provider, subject đã duyệt, provenance, admission, notice và quyết định xóa hay thu hồi hiện hành. Admin xác minh độc lập rồi mới ghi mapping một-một sang principal mới và kiểm FK. Không ghép bằng email, không phục hồi session, challenge, lời mời hay tự cấp lại admin. Thiếu bằng chứng thì tiếp tục đóng. Ngày 51–52 phải diễn tập lại với gói phục hồi và quyền hiện hành. G03 và G09 còn mở.

## Ngày công 5 · Đăng ký và đăng nhập email

Ngày 27–28/12/2026, giờ Việt Nam. Bắt đầu từ `main` sạch tại `db09b4e`, dùng schema và RPC Ngày 4. Chỉ thử nội bộ với dữ liệu tạm. Email chưa xác minh quyền sở hữu, phiên bản thông báo nội bộ là `poc-email-v1`.

### Môi trường và bản chạy

- Trước khi chạy, GitHub Pro hiển thị compute 0,04/18 USD, storage 0/2 GB và chi phí Actions phải trả 0 USD. Render Free hiển thị 617,5/750 giờ, 72 MB/5 GB và 15/500 phút pipeline. Supabase Free hiển thị DB 27/500 MB, egress 0,05/5 GB, 0/50.000 MAU. Không thêm thẻ hay bật thanh toán.
- [Backend trên main](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52142831670) và [Android trên main](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52142831643) đạt tại `ccc5d02`. Lượt PR đầu thiếu checksum gián tiếp, đã sửa tại `d3295d8`. Lượt kiểm lại [Go](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52140772956) đạt lint, vet, 14 hàm test cấp cao nhất, race và build. [Android](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52140772949) đạt 3/3 unit test, lint và assembleRelease.
- Render còn chạy `16f6df6` sau push. Sau khi cấu hình publishable key và yêu cầu build lại, log ghi checkout `ccc5d02` lúc 00 giờ 24 phút 40, Go 1.24.13, Live lúc 00 giờ 25 phút 19 ngày 28/12. Chưa chứng minh tự triển khai sau push.
- [Lượt ký](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52143541022) ban đầu dừng đúng giới hạn ba APK. Đã sao lưu ZIP debug cũ nhất ngoài repo, đối chiếu SHA-256 rồi xóa riêng artifact `17979521421` theo phê duyệt. Lần hai ký thành công. [Artifact ký](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52143541022/artifacts/17989554293) có hạn lưu. APK 12.915.881 byte, SHA-256 `e3c82d162a96af6524256f0b48f34540c7e9e6b92af55dadacdbd8f14fdbecd7`, cùng chứng thư bản ký Ngày 3.

### Kết quả kiểm chứng

| Phạm vi | Bằng chứng và kết quả |
|---|---|
| [Go với Supabase giả lập](../backend/internal/modules/auth/email_test.go) | Kiểm chuẩn hóa, biên độ dài, tách khóa, tranh lời mời, mã sai/hết hạn, tài khoản có sẵn, nhiều identity, notice thiếu/sai/cũ và nhận đúng phiên bản. Lỗi DB xác định rollback thì dọn đúng tài khoản mới. Mất phản hồi thì không xóa mù. Kiểm giới hạn đăng ký, đăng nhập, 429 và Retry-After. |
| [Guard](../backend/internal/modules/auth/guard.go) | Test handler trên CI dùng JWT ký bằng khóa thử. Sai chữ ký hoặc claim trả 401, thiếu phiên trả 403, RPC lỗi trả 503. Hai lần gọi hợp lệ đều đọc lại phiên. Chưa có route nghiệp vụ để đo guard xuyên suốt trên Render. |
| Supabase SQL Editor | Đã áp [migration 004](../backend/migrations/004_session_user.sql). Chỉ service_role trong ba vai trò API có EXECUTE. Chạy riêng phần thử phiên với principal SQL giả và rollback. Đúng chủ trả đúng hồ sơ, sai chủ hoặc sai phiên bị từ chối. Chặn ban, DELETING, phiên hết hạn hoặc bị thu hồi và claim mã không tồn tại hoặc hết hạn. Sau rollback có 0 user Auth, 0 phiên ứng dụng và 3 lời mời thử. Chưa chạy lại toàn bộ [bộ SQL](../backend/tests/auth.sql). |
| Render và Supabase thật | Kho riêng, workflow `c9d1ef8`, lượt `52148580251` đạt. Ready, auto-confirm và JWKS bất đối xứng đạt. Hai POST register song song với cùng mã trả 201 và 403 REGISTRATION_NOT_AVAILABLE. Đúng một chủ, profile, binding khớp identity_id và phiên. Tên hiển thị về NFC, email_ownership_verified=false, expires_in=900. Username trùng trả 409, lời mời thứ hai chưa bị dùng, không còn principal tạo thừa. |
| Đăng nhập thật | Sai mật khẩu trả 401. Version cũ trả 403 NOTICE_ACCEPTANCE_REQUIRED kèm version hiện hành, không thêm phiên ứng dụng. Đăng nhập bình thường và đăng nhập lại với version hiện hành đều trả 200. Tài khoản tự đăng ký thẳng qua Auth bị API từ chối 403 ACCESS_NOT_AVAILABLE. Tổng cộng 1 user ứng dụng và 3 phiên trước dọn. Workflow xóa 2 principal còn lại, kiểm lại 0 user và 0 phiên ứng dụng. GitHub API xác nhận còn 0 secret trong kho riêng. |

### Android và bàn giao

- Cài đè APK ký trên Pixel 4 API 29 theo lựa chọn của chủ dự án. Hai cách cài ban đầu mất dịch vụ package, log Android Watchdog ghi nhận treo luồng hệ thống. Sau khi khởi động lại AVD, Package Manager giữ dữ liệu và SHA-256 của base.apk khớp bản ký. Dùng ADB khi trình điều khiển không khởi tạo được. Không chạy Gradle trên laptop.
- Từ Bắt đầu mở [Đăng nhập](android/email-dang-nhap.png), vào [Tạo tài khoản](android/email-dang-ky.png) và đọc [Thông báo](android/email-thong-bao.png). Sau Đã đọc, ô đồng ý vẫn trống. Với đủ năm trường, nút Đăng ký bị khóa trước khi chọn đồng ý và bật sau khi chọn. Máy ảo có lúc không vẽ lại nội dung, đồng hồ đứng ở 2 giờ 09 và thao tác nhập bị mất ký tự. Đã đối soát mã chưa dùng, mở lại ứng dụng, kiểm đúng dữ liệu thử và độ dài hai trường che trước khi gửi lại.
- [Đăng ký thành công](android/email-sau-dang-ky.png) hiển thị tên thử và cảnh báo email chưa xác minh. Đối soát theo lời mời riêng của máy ảo cho thấy mã đã dùng, đúng 1 user, 1 profile, 1 binding và 1 phiên. Quay lại xóa thông tin đăng nhập trong bộ nhớ. Đăng nhập lại thành công trên cùng APK, số phiên tăng từ 1 lên 2, ba số đếm còn lại đều giữ nguyên. Hai ảnh kết quả có cùng SHA-256 nên chỉ lưu một ảnh. Chưa có chức năng thu hồi phiên từ màn này.
- Đã xem [Đăng nhập tối](android/email-dang-nhap-toi.png), [Tạo tài khoản tối](android/email-dang-ky-toi.png) và [Thông báo tối](android/email-thong-bao-toi.png). Biểu tượng thanh trạng thái khó thấy trên nền tối, cùng hiện tượng ở Display của Android. Đã trả hệ thống về sáng và xác nhận `night=no`.
- Đã đối chiếu với mã HTML, CSS và ba ảnh gốc trong ZEXEN_UI_DEMO.html. Trình duyệt chặn mở tệp cục bộ nên chưa so được hai ảnh cùng trạng thái với demo đã kết xuất. Chỉ có luồng email, chưa có nút Google và đường phân cách của luồng tiếp theo. Không kiểm trên điện thoại vật lý theo lựa chọn dùng Pixel 4.
- Sau khi xóa tài khoản khớp chủ lời mời, email và username thử cùng ba lời mời theo mã băm, SQL Editor đếm 0 dòng từng bảng auth.users, auth.identities, auth.sessions, auth.refresh_tokens, public.users, public.user_profiles, public.app_auth_bindings, public.app_sessions và public.auth_invitations. Đã xóa tệp tạm mã hóa dùng khi nhập trên máy ảo.
- Bàn giao `auth.Guard` để bọc route upload Ngày 8. Khi ghi phải kiểm lại dưới khóa. Ngày 13–15 dùng lại API và biểu mẫu email. Chưa có bằng chứng phân biệt từng IP sau proxy Render, giới hạn theo địa chỉ kết nối có thể dùng chung. Chưa mở tester. Còn thiếu đối chiếu trực quan đầy đủ với demo nên chưa chốt nghiệm thu.

## Ngày công 6 · Đăng nhập Google theo lời mời

Ngày 28/12/2026, giờ Việt Nam. Đầu vào là `main` sạch tại `4eb15be`. Đã kiểm tra bằng chứng chứng thư, schema và đăng nhập email của Ngày 3–5. [PR đăng nhập Google](https://github.com/Nguyen-Phi-Long-702/Zexen/pull/2) tích hợp bằng fast-forward tới `14fd781`.

### Môi trường

- Trước CI, GitHub Pro báo compute 0,04/18 USD, lưu trữ 0/2 GB, chi phí Actions phải trả 0 USD. Đã sao lưu ZIP debug `17980157051` ngoài Git, đối chiếu SHA-256 với GitHub rồi xóa riêng artifact đó theo phê duyệt. Còn hai APK ký trước khi ký bản mới.
- Supabase Free báo DB 27/500 MB, egress 0,05/5 GB và 6/50.000 MAU. Render Go Free dùng 621,95/750 giờ, 72 MB/5 GB và 16/500 phút pipeline. Google Cloud không liên kết tài khoản thanh toán. Google Auth Platform ở chế độ Testing, 0/100 người dùng. Không thêm thẻ hay tạo khóa mới.
- Dùng Web client công khai của Zexen làm audience. Tham khảo [Credential Manager](https://developer.android.com/identity/sign-in/credential-manager-siwg-implementation), [kiểm tra Google ID token](https://developers.google.com/identity/gsi/web/guides/verify-google-id-token) và [luồng trao đổi ID token của Supabase](https://github.com/supabase/auth/blob/master/internal/api/token_oidc.go). Kiểm tra phiên tạo mới dựa trên việc Auth tạo user và phiên đầu trong cùng giao dịch. Khi không có bằng chứng này, từ chối tiếp nhận và chuyển quản trị viên xác minh.

### Kiểm chứng T01, T10 và T12

| Phạm vi | Kết quả |
|---|---|
| [Backend PR](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52167406619) | Lint 0 lỗi, vet, 16 hàm kiểm thử cấp cao nhất với race và build đạt. [Fixture Google](../backend/internal/modules/auth/google_test.go) dùng khóa ký thử và HTTP giả lập. Cả 25 ca con đạt, gồm hai yêu cầu đồng thời chỉ exchange một lần, từ chối replay sau lỗi, sai chữ ký, issuer, audience, expiry, nonce, JWT Supabase sai, thiếu lời mời, sai notice, nhiều identity, metadata giả và nguồn gốc không rõ. Kiểm riêng giới hạn challenge và đăng nhập, HTTP 429 có Retry-After. [Fixture email](../backend/internal/modules/auth/email_test.go) từ chối identity chỉ có Google. |
| Supabase thật, identity SQL giả | Đã chạy thử [migration](../backend/migrations/005_google.sql) cùng [fixture](../backend/tests/google.sql) rồi rollback. Thử thêm email tạo sẵn và email đã tiếp nhận cùng địa chỉ với Google, đăng nhập email trên binding Google và thêm identity email vào Google. Các nhánh đều bị chặn, giữ binding và số phiên. Sau đó áp migration, chạy lại fixture kiểm quyền, replay, phiên khác giao dịch, tiếp nhận mới, đăng nhập lại và chặn ghi đè hồ sơ. Sau rollback có 1 trigger ghi nhận phiên mới, 0 user Auth và ứng dụng, 0 binding, phiên ứng dụng, challenge và lời mời. |
| [Android PR](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52167406581) | [Lockfile](../android/app/gradle.lockfile) lấy từ [lượt tạo trên cloud](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52166431824) ở nhánh riêng. Workflow tạm không vào main. Lint, 5/5 unit test và assembleRelease đạt. [Kiểm thử Android](../android/app/src/test/java/com/philong/zexen/GoogleTest.kt) dùng HTTP giả để kiểm SHA-256 hex, nonce gốc và trường gửi theo từng trường hợp. |

### Triển khai và Android

- Cả [backend](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52168127493) và [Android](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52168127536) trên main đạt tại `14fd781`. Render đặt After CI Checks Pass nhưng Events vẫn hiện `ccc5d02` khi kiểm tra. Đã chọn Deploy latest commit. Log triển khai Render ghi checkout đúng SHA lúc 03:43:02, compiler và tiến trình Go 1.24.13, Live lúc 03:43:37. Chưa chứng minh tự triển khai.
- Người dùng mới nhận biểu mẫu sau khi Google xác thực và máy chủ xác định chưa có tài khoản. Tiếp tục yêu cầu chọn lại đúng tài khoản với challenge mới. Dùng username chuẩn hóa làm tên hiển thị ban đầu vì F.1 không nhận display_name. Thông báo nội bộ Google `poc-google-v1` tách khỏi `poc-email-v1`. Khi tài khoản không khớp hoặc không đủ bằng chứng, giữ nguyên binding và chuyển quản trị viên xác minh.
- [Lượt ký](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52168626858) chạy lại đủ 5/5 unit test. [ZIP ký](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52168626858/artifacts/17998678775) khớp SHA-256 GitHub `6ba9f12def86599a3c4b41e57723084e82ab651e8bc5b17819a7f4d6e0ac85aa`. Bản release không debug, package `com.philong.zexen`, versionCode 2, versionName 1.0, 13.862.580 byte. SHA-256 APK `98949588fca2e32ec2a981bf4333a72b805f3d678ffb07c5989346a6f71440a2` trùng log ký. SHA-1 và SHA-256 chứng thư trùng bản ký Ngày 3.
- Pixel 4 API 29 dùng image Google Play. AVD ở trạng thái tắt khi kiểm tra, đã khởi động lại đúng AVD. Bản cũ không có nút Google. Cài đè thành công, từ Bắt đầu mở [Đăng nhập sáng](android/google-dang-nhap.png) và kiểm [Đăng nhập tối](android/google-dang-nhap-toi.png). Kiểm tra cây giao diện và ảnh thấy đường phân cách, logo bốn màu và nút Tiếp tục với Google. Thanh trạng thái tối còn khó đọc, cũng thấy trên màn Display của hệ thống. Đã trả về sáng.
- Chọn Google trên APK ký chuyển qua Đang đăng nhập và Google Play Services. Máy chưa có tài khoản thử. Đã bỏ qua dò tài khoản bằng số điện thoại, dừng ở [biểu mẫu Google trống](android/google-tai-khoan.png), không nhập thông tin. Back quay lại đăng nhập, thử lại từ giao diện tối mở luồng Google lần nữa. Trước thử có 0 challenge. Sau hai lần mở và hủy, SQL đếm 2 hash khác nhau, cả hai có 64 chữ số hex và TTL 10 phút, 0 đã dùng, 0 user Auth, 0 phiên ứng dụng. Hai bản ghi chờ dọn theo retention, không dùng làm phiên.

### Bàn giao và phần chờ

- Đã đối chiếu HTML, CSS và SVG gốc của Đăng nhập, chọn Google, Hoàn tất hồ sơ và thông báo. Trình duyệt chặn tệp cục bộ nên chưa so ảnh cùng trạng thái với demo đã kết xuất. Giao diện chọn hoặc thêm tài khoản do hệ thống cung cấp. Chưa kiểm màn hoàn tất hồ sơ và tiếp nhận lại thông báo Google trên Pixel 4.
- **Ngày 6 và G03 còn mở.** Theo phạm vi chủ dự án duyệt, dừng trước khi dùng tài khoản Google. Chưa có ID token Google thật để kiểm audience, nonce, trao đổi qua Supabase, phiên đầu cùng giao dịch, đăng nhập lại và auto-link thật. Chưa xác nhận phân biệt IP qua proxy Render. Giữ bộ kiểm tra collision trong CI. Chưa mở tester hoặc mở rộng PoC media, chưa chuyển sang Ngày 7.

## Ngày 7 — Chuẩn bị video SDR trên Android

Ngày 28/12/2026, giờ Việt Nam. Bắt đầu từ `main` sạch tại `4c644d4`. Dùng bộ công cụ và chứng thư Ngày 3. Google thật và G03 của Ngày 6 vẫn chờ. Chủ dự án chọn Pixel 4 API 29 và không đăng nhập. Không gọi API nghiệp vụ, không gửi media tới nhà cung cấp.

### Phạm vi và cách đối chiếu

- [Màn chuẩn bị](../android/app/src/main/java/com/philong/zexen/presentation/VideoScreen.kt) mở từ Tài khoản sau đăng nhập. Phạm vi xử lý gắn với chủ và phiên, mỗi lần chọn có coroutine và thư mục cache riêng. Dùng [PickVisualMedia](https://developer.android.com/training/data-storage/shared/photopicker) cho một video, hỗ trợ ACTION_OPEN_DOCUMENT qua AndroidX. Không thêm quyền camera, ghi âm hay đọc cả thư viện.
- [Kiểm tra tệp](../android/app/src/main/java/com/philong/zexen/media/VideoFiles.kt) đọc qua ContentResolver, kiểm dung lượng và đếm byte trong khi sao chép. [Xuất](../android/app/src/main/java/com/philong/zexen/media/VideoExport.kt) dùng Transformer, H.264 với bitrate yêu cầu 2 Mbps, AAC nếu có âm thanh, InAppMp4Muxer 1.9.0. Đọc lại tệp, kiểm moov trước mdat, tạo JPEG ở min(1 giây, nửa thời lượng). Hai tệp chỉ đọc có SHA-256 và byte thực, mỗi lần chuẩn bị mới có UUID mới. Chưa có caption, hashtag, fingerprint phía máy chủ hoặc gửi multipart.
- Đối chiếu mã HTML, CSS và tài nguyên gốc của pick, picker, selecting, export, discard, caption và các lỗi. Edge chặn mở trực tiếp file cục bộ. Chưa có cặp ảnh demo đã kết xuất và ứng dụng cùng trạng thái. Không dựng nút nháp, thanh điều hướng, trình phát hoặc thao tác đăng khi chưa có chức năng.
- GitHub Pro trước khi chạy hiển thị compute 0,04/18 USD, lưu trữ 0/2 GB, phí Actions 0,70 USD được giảm đủ, phải trả 0 USD. Không thêm thẻ, bật thanh toán hoặc tạo khóa.
- [Kiểm tra PR](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52171584286) tại `17dd9d8` qua lint, 9/9 unit test, assembleRelease và kiểm manifest. [Bốn test media](../android/app/src/test/java/com/philong/zexen/media/MediaChecksTest.kt) kiểm biên số học 100/50 MiB, 60 giây và ngay trên ngưỡng, kích thước, hộp MP4 hợp lệ/lỗi, hash và giới hạn JPEG. Không coi số giả lập là tệp xuất 50 MiB thực.
- [PR thử riêng](https://github.com/Nguyen-Phi-Long-702/Zexen/pull/3) có [clip tổng hợp](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52171104753) và [mẫu xoay đã xác nhận](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52171937254). Không dùng `rotated.mp4` ban đầu làm bằng chứng vì ma trận không xoay. FFprobe báo `rotate90.mp4` có rotation -90. Nguồn HDR chỉ mô phỏng cờ PQ và HLG. Mẫu không thuộc kho demo.

### Pixel 4, Android 10, API 29

[APK thử](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52171652528) biên dịch mã `17dd9d8` với launcher tách biệt, bỏ quyền Internet trong manifest nguồn và thêm điểm ghi số đo, mô phỏng lỗi. SHA-256 APK `1b644205d7fe4023cad57a1ad98f0c4f4a9a01c4d7dd305731aae4134963f407`. Chọn clip thủ công qua ADB và Photo Picker của Google Play Services. [Mở thư viện](android/video-chon.png), [bản dọc](android/video-portrait.png), [WebM](android/video-webm.png). Không sử dụng tài khoản. Các số đo dưới đây là của gói thử, không dùng ước lượng tốc độ trên điện thoại.

| Nguồn | Bản xuất H.264 SDR, kích thước hiển thị, âm thanh | MP4 / JPEG (byte) | Kết thúc moov (byte) | Thời gian chuẩn bị |
|---|---|---:|---:|---:|
| portrait.mp4, 810 × 1440, 5 giây, AAC im lặng | 720 × 1280, rotation 90°, 5.000 ms, AAC | 1.626.788 / 70.902 | 5.394 | 60.018 ms |
| vp9.webm, 640 × 360, 3 giây | 640 × 360, 2.999 ms, không tiếng | 988.743 / 24.905 | 1.853 | 44.735 ms |
| sample.webm, 320 × 240, 1 giây | 320 × 240, 999 ms, không tiếng | 526.955 / 14.174 | 1.019 | 25.191 ms |
| [limit60.mp4](android/video-sixty.png), 320 × 180, 60 giây | 320 × 180, 60.000 ms, không tiếng | 10.532.360 / 11.186 | 17.928 | 71.514 ms |

- Cả bốn có transfer 3 ở đầu ra, không nhận callback fallback, kích thước JPEG bằng kích thước hiển thị. Hai cặp đầu được đối chiếu thêm bằng sha256sum trên máy ảo. Với bản dọc, MP4 `e53a71fe37bb0e87c18f07bee5c11a624d0f64966849f414fbcda52bd577995a`, JPEG `9694dcb0b486e51129b5754f64f9555ad11dc9b5f6d1ec38b737153f575f2322`.
- rotate90.mp4 đọc thành 360 × 640, rotation 90°, 3 giây. Sau khi máy ảo khởi động lại, thấy MP4 1.132.757 byte, ftyp dài 28 và moov dài 1.473 byte, JPEG 23.469 byte ở cache chỉ đọc. Mở lại ứng dụng đã dọn thư mục này. Log hoàn tất lần đầu bị mất sau khởi động lại.
- [61 giây](android/video-limit61.png) trả LIMIT. [HLG](android/video-color1.png), PQ và thiếu thông tin màu có transfer lần lượt 7, 6 và null, đều trả COLOR. MKV không hỗ trợ trả UNSUPPORTED. Ứng dụng hướng dẫn chọn lại và cache không còn tệp xuất.
- Tệp MP4 cắt còn 400 byte bị từ chối. Hai lần chèn IOException ENOSPC trong bản thử, ngay sau khi Transformer trả về và trước bước tạo JPEG khi nhấn Thử lại, đều cho [hướng dẫn dọn bộ nhớ](android/video-space.png), cache trống. Đây là giả lập lỗi, chưa đo khi phân vùng thật hết dung lượng giữa lúc ghi.
- Ảnh [trước sửa](android/video-dang-xuat.png) thiếu ảnh xem trước, báo 100% khi vẫn còn ghi MP4. `abc6807` lấy khung hình thu nhỏ cho màn nén, chuyển sang chỉ báo không xác định khi chưa có tiến độ hoặc đang kết thúc. Bản xuất và JPEG vẫn giữ nguyên tỷ lệ. [CI sau sửa](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52173522907) qua 9/9 test, lint và build release. [PR ứng dụng](https://github.com/Nguyen-Phi-Long-702/Zexen/pull/4) vào main bằng fast-forward.
- [APK thử sau sửa](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52173631786) dùng mã `abc6807`, SHA-256 APK `25ac4cc17c2d54979ed65b36638730eb7046b88ddfe108e8ae4384640fc21344`. [Chọn ở chế độ tối](android/video-pick-dark.png), [đang chuẩn bị tối](android/video-compress-dark.png), [xác nhận bỏ](android/video-discard.png), [đang chuẩn bị sáng](android/video-compress-light.png). Khung dọc của ảnh xem trước cắt hai bên clip ngang theo demo, không cắt MP4 hay JPEG. Đã trả hệ thống về chế độ sáng.
- Hủy lần xuất clip 60 giây khi đang ghi MP4. Lúc 04:29:52, log có JobCancellationException, dịch vụ quản lý tài nguyên Android ghi removeResource cho cả hai codec của tiến trình, cache trống và màn chọn hiện lại. Chọn clip mới sau hủy không thấy kết quả cũ ghi đè. Bỏ kết quả và Back từ bộ chọn cũng trả về màn chọn với cache trống.
- [Thử lại mẫu xoay](android/video-rotate.png) sau hủy, thời gian 31.887 ms. H.264 SDR, rotation 90°, 360 × 640, 3.000 ms, không audio, moov kết thúc ở byte 1.509, không có fallback. JPEG 360 × 640 thấy mốc 1 giây của mẫu. Cặp tệp tổng hợp lưu riêng ngoài Git trong `Xuat-abc6807`, đối chiếu bản sao với số đo ứng dụng.
  - `video.mp4` 1.130.988 byte, SHA-256 `196783da5a8383a10c9c8ec531590ea12674337a3b410086e472732e3b64e3f5`.
  - `cover.jpg` 24.738 byte, SHA-256 `c774c96d8be2dfbb70801e66f4cf017e439e8b78e820bcb45eea41b250a9812e`.

### CI và APK ký

- [CI main](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52173982506) qua lint, 9/9 unit test và build. Trước khi ký có ba APK còn hạn. Đã sao lưu ZIP `17983990180` ngoài Git và kiểm SHA-256 `b083f4ac19db0ea8ff02530ee28e15fbf8fe03b03550c2091edc1dd4783c58ce` khớp GitHub trước khi xóa riêng artifact này theo phê duyệt. Đã xác nhận còn hai bản cũ.
- [Lượt ký abc6807](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52174436952) chạy lại 9/9 unit test, kiểm APK release và chứng thư. SHA-256 chứng thư khớp Ngày 3. [ZIP có thời hạn](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52174436952/artifacts/18001183605) có SHA-256 `a29c87cc347a08a6d3053c3f847fc6345f8c4753d242b01f0f056289c5b2e199`. APK 13.895.460 byte, SHA-256 `9944f62031e36b16d31b347026467141d5810df54df7b1f647a367725c0dba12`.
- Đã kiểm lại SHA-256 ZIP, APK và bản cài. Gỡ hai gói thử sau khi đối chiếu checksum. Cài đè từ `14fd781` lên Pixel 4 thành công, base.apk khớp SHA-256 APK ký, versionCode 2, versionName 1.0, min 26, target 35. Bắt đầu mở Đăng nhập, thấy biểu mẫu email và nút Google. Dừng trước khi đăng nhập. Không tạo khóa mới.

### Kiểm tra bổ sung trên Pixel 4, API 29

[PR thử riêng](https://github.com/Nguyen-Phi-Long-702/Zexen/pull/5) xuất phát từ `8c9220b`. Lượt đầu lỗi kiểu trả về nullable khi mở tệp. [Lượt sau sửa](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52176459462) tại `ccf76b2` tạo ba MP4 SDR tổng hợp bằng FFmpeg và biên dịch gói `com.philong.zexen.boundary`. Đã đối chiếu SHA-256 ZIP với GitHub và APK cài trên máy với CI (`4d07f3f89a3f6a8532a5e0a422151dd26ed308167f469ff4f7b870916c840ddd`). Gói thử mở thẳng màn video, không có quyền Internet, camera, ghi âm hoặc đọc/ghi bộ nhớ rộng.

**Biên kích thước và giải mã.** Clip cơ sở H.264 SDR 320 × 180, không âm thanh, 1 giây, 21.608 byte. Gói thử nối hộp MP4 `free` vào nguồn hoặc vào MP4 sau khi Transformer hoàn tất, trước khi ứng dụng kiểm tra. Đây là phép đo giới hạn trên tệp có kích thước xác định. Phần đệm không phải dữ liệu do encoder sinh ra. Ảnh ở bảng ghi nhận kết quả chức năng. Launcher thử này thiếu khoảng đệm thanh hệ thống của NavHost bản chính.

| Ca trên máy ảo | Kết quả quan sát |
|---|---|
| Nguồn 104.857.600 byte | Chấp nhận. MP4 436.115 byte, H.264 SDR 320 × 180, 1.000.000 µs, moov kết thúc ở byte 788, JPEG 11.556 byte. |
| Nguồn 21.608 byte qua pipe | Độ dài khai báo −1. MP4 khớp bản xuất từ nguồn có đệm 100 MiB, SHA-256 `9383702e9250ac16cdd6764296108d96cdffc3f095649602d4b81e59379abec2`. |
| [Nguồn 104.857.601 byte](android/video-source-over.png) | Khi khai báo độ dài, dừng ở bước đọc. Khi nhà cung cấp thử truyền qua pipe với độ dài −1, đếm byte rồi chặn. Cả hai trả LIMIT và cache trống. |
| [Đầu ra 52.428.800 byte](android/video-output-50.png) | Từ MP4 435.572 byte. Đọc lại H.264 SDR, 320 × 180, 0°, 916.666 µs, moov kết thúc ở byte 788. JPEG 11.543 byte. Cả hai chỉ đọc. |
| [Đầu ra 52.428.801 byte](android/video-output-over.png) | Từ MP4 435.572 byte. Trả OUTPUT_SIZE trước bước ảnh bìa, hướng dẫn chọn clip ngắn hơn, cache trống. |
| [MP4 H.264 SDR 8192 × 4320](android/video-decoder.png) | FFprobe xác nhận 1 giây, 2.945.759 byte. MediaExtractor đọc được một track AVC, transfer 3. MediaCodecList không tìm được decoder cho cấu hình này. Trả UNSUPPORTED, có nút chọn lại, cache trống. |
| MP4 AV1 SDR 192 × 108 | FFprobe xác nhận 1 giây, 6.587 byte. MediaExtractor đọc được video/av01, transfer 3. Decoder null, trả UNSUPPORTED và xóa thư mục tạm. |

Đo bằng sha256sum trong gói thử, SHA-256 của MP4 đúng 50 MiB khớp kết quả ứng dụng `e49bdd68d875ba0d8fad39a17422b9f1733261650432ecd7402bc4978f2ecdba`. SHA-256 JPEG `28919373dcbb4ff25b7480d9bc86a61f63b284d5b67a448ab79f04467e806b53`.

**Hết chỗ trong lúc ghi.** Dùng `StorageManager.openProxyFileDescriptor` để trả ENOSPC khi ghi vào tệp ảo. Khi muxer xử lý mẫu thứ tư (3.132 byte), chuỗi lỗi là ExportException → MuxerException → IOException → errno 28 ở bước EXPORT. Khi ghi 11.556 byte JPEG, nhận IOException → errno 28 ở bước COVER. Cả hai báo SPACE, đã xóa thư mục xuất và kiểm tra cache trống. Không làm đầy phân vùng dữ liệu của thiết bị.

[Gói thử tiếp theo](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52177720933) tại `51bbaf9` có cùng safeDrawingPadding với NavHost bản chính. SHA-256 APK đã đối chiếu `ad578fbeaa0338b7c9a18017985313ce02ec1e0b0b3793487fd138690d6a4984`. Giới hạn ghi chỉ áp dụng một lần. Khi gặp ENOSPC ở bước EXPORT, đã thấy thông báo giải phóng bộ nhớ, cache trống. Nhấn [Thử lại](android/video-retry.png) xuất được MP4 436.115 byte với SHA-256 như dòng pipe, JPEG 11.556 byte, chất lượng 92, mốc trích 500.000 µs cho video 1 giây.

**Quyền tạm của DocumentsUI.** Gói thử yêu cầu trực tiếp ACTION_OPEN_DOCUMENT với bộ lọc video. Đã xác nhận intent và PickActivity của Android. Pixel 4 còn Photo Picker của Google Play Services nên chưa đo nhánh tự chọn fallback của AndroidX khi không có picker.

1. Chọn `silent.mp4` 126.456 byte từ bộ tổng hợp. Quyền đọc trả 0. Xuất MP4 H.264 SDR 640 × 360, 0°, không tiếng, moov đến byte 1.509, MP4 1.126.856 byte, JPEG 23.569 byte. Sau khi buộc dừng và mở lại gói thử, quyền vẫn trả 0.
2. Gỡ đúng gói thử sau khi xác thực SHA-256, cài bản thử kế tiếp và cấp lại riêng chuỗi URI mẫu, không cấp quyền. Kiểm tra trả −1. ContentResolver ném SecurityException, ứng dụng trả READ, dọn cache và hiện [Cần chọn lại video](android/video-uri-denied.png).
3. Nhấn Chọn video khác, [chọn lại cùng tệp](android/video-reselect.png). Quyền trở lại 0. MP4 có SHA-256 `773a58f804ad3de2067a4361752c7f19225b79be0d82082b1dd7678f23717f58`, trùng lần đầu, JPEG trích ở 1.000.000 µs. Chỉ gói thử lưu URI cục bộ cho phép đo.

**Sai lệch phát hiện khi kiểm lại.** Nguồn silent.mp4 dài 3 giây. Hai lượt qua DocumentsUI cho 2.958.333 µs. Lượt mở lại khi còn quyền cho 2.833.333 µs. Đọc bảng stsz trên Pixel 4 sau chọn lại thấy 68 mẫu hình so với 72 của nguồn. Với clip nhiễu 1280 × 720, 4 hình/giây, 2.718.039 byte, OMX.google.h264.encoder báo lỗi 0x80001001. Ứng dụng trả EXPORT và dọn cache trước khi tạo ảnh bìa.

### Kiểm lại khung hình và chất lượng ảnh bìa

Sau khi Pixel 4 khởi động lại, cache của phép thử video50 tại `51bbaf9` còn MP4 52.428.800 byte và JPEG 11.556 byte, đều chỉ đọc. Bảng mdhd cho 90.000 đơn vị trên thang 90.000, đủ 1 giây. Bảng stsz chỉ có 8 mẫu hình của nguồn 12 hình. Log hoàn tất lần này không còn. Thời lượng khớp chưa đủ để xác nhận giữ nguyên khung hình.

[Gói đo khung hình](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52179398009) tại `b2be0a4`, SHA-256 APK `1ce2067b5e3a0b6a3df728c37aff5cff1c2f759f2dd430d9e32f1679909b4979`. Đối chiếu cùng tệp tổng hợp silent.mp4 có SHA-256 `b042e61030f6f9e6983033697495aa2fedfc7972d50236a2fd35c51ad78fc249`. Đếm bằng MediaExtractor ở nguồn và đầu ra. Cùng encoder OMX.google.h264.encoder, H.264 SDR 640 × 360, mỗi lượt thành công dài 3 giây, mốc mẫu cuối 2.958.333 µs. Xác định decoder đang chạy qua MediaCodec, tách riêng kết quả tìm codec khả dụng trước xuất.

| Decoder | Khung nguồn → xuất | MP4 / JPEG (byte) | Kết thúc moov (byte) |
|---|---:|---:|---:|
| OMX.android.goldfish.h264.decoder mặc định | 72 → 68 | 1.127.385 / 23.147 | 1.509 |
| OMX.google.h264.decoder khi ưu tiên phần mềm trong gói thử | 72 → 72 | 1.170.271 / 22.835 | 1.549 |

Lượt mặc định đầu tiên trả EXPORT, log có timeout khi giải phóng trình phát, cache trống. Bảng ghi lượt đối chứng chạy lại thành công. [Bản sửa](https://github.com/Nguyen-Phi-Long-702/Zexen/pull/6) xếp riêng bộ giải mã H.264 Goldfish sau các lựa chọn khác. Khi chỉ có Goldfish, nó vẫn có thể được chọn.

Thử riêng bước tạo ảnh bìa bằng MP4 nhiễu đã có sẵn, bỏ qua Transformer trong gói đo. Trích ở 500.000 µs, JPEG chất lượng 92 và 82 lần lượt 704.800 và 574.318 byte nên bị loại. Chất lượng 72 đạt 500.434 byte, dưới 524.288 byte. Tệp chỉ đọc, SHA-256 `553edd48d53227fcf6cc1f2c5eaf893c43e3c7e0cf5661d2b4daaf276501f741`. Không tính lượt này là xuất video thành công.

### Kết quả sau khi sửa lựa chọn decoder

[CI của PR](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52234963470) và [CI main](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52235974643) tại `8e07493` đều qua lint, 9/9 unit test và build release. [Gói kiểm lại](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52235055857) đối chiếu thư mục Android với commit này trước khi gắn bộ đo. APK thử có SHA-256 `152b4bed2261eeadcf6d4f56783c3890ff181288cef4c69141f41ab05b5c9e7f`, khớp CI và bản cài. Không bật chế độ ép dùng phần mềm. MediaCodec xác nhận Transformer chọn OMX.google.h264.decoder cho hai clip H.264 dưới đây.

- [Clip 3 giây](android/video-frames.png) giữ 72/72 khung, mốc cuối 2.958.333 µs, moov đến byte 1.549. MP4 1.170.271 byte, SHA-256 `4ee60d07b9ccd118a9dc91b333b593958c0374478bec81bd5cc0e156a7ca5011`, trùng đầu ra đối chứng dùng decoder phần mềm. JPEG 22.835 byte ở 1 giây, SHA-256 `0f490943ef09c045f68bf108b327df8b941fee6e6525e3b233493dbcc568a662`.
- [Clip 1 giây](android/video-frames-50.png) giữ 12/12 khung, mốc cuối 916.666 µs, moov đến byte 828. MP4 462.439 byte đệm đến 52.428.800 byte, SHA-256 `12ab8828f5e18eeec4c44299a61dc9483b0a8a6f9b1274f80467bd4e4792f576`. JPEG 11.477 byte ở 0,5 giây, SHA-256 `cb7b87c201af906e67ac62a42e73e8def41daef6b13cb2afa987b8803728ad53`. Cùng MP4 đệm đến 52.428.801 byte trả OUTPUT_SIZE và cache trống.
- Clip nhiễu vẫn gặp lỗi 0x80001001 của encoder sau khi đổi decoder. Ứng dụng báo EXPORT, không trả bản sẵn sàng, cache trống. Chưa xuất thành công clip này trên Pixel 4.
- [Video dọc có AAC](android/video-frames-portrait.png) từ 810 × 1440 xuống 720 × 1280, 5 giây, rotation 90°, MP4 1.670.760 byte, JPEG 63.020 byte, moov đến byte 5.434. Track đầu của bản xuất là âm thanh (236 mẫu). Đối chiếu bảng stsz của track vide cho 120 mẫu hình, bằng nguồn. Clip rotate90.mp4 không tiếng giữ 72/72 khung, 3 giây, 360 × 640, rotation 90°, moov đến byte 1.549, MP4 1.172.565 byte và JPEG 22.588 byte.
- Trước [lượt ký](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52236426468), sao lưu ZIP cũ nhất `17989554293` ngoài Git, kiểm SHA-256 `79dc2c159c2a377faa0c370eeffaaa0641f37944d9a040cd7ed8cf79bc6a5fc4` khớp rồi mới xóa artifact đó. ZIP mới `18027325052` khớp SHA-256 `85c4afcefc89d5291b06e63b43776a02814212e2c32cbd2dcba26cb5ffae5680`. APK ký của `8e07493` có 13.895.460 byte, SHA-256 `f16d001b542db94b414be6fb90016955cf3ef06c2fac6d9c67a5e48dda9aca7e`, chưa cài bản này.

### Kiểm tra WebM sau khi đổi decoder

Gói thử trên mã `8e07493` vẫn dùng OMX.android.goldfish.vp9.decoder cho vp9.webm. Cùng nguồn 257.569 byte, SHA-256 `0d1df6c9f4cf7204253bd8df36a4b4e44ca6db5946cd35cc3272f9279e88ed48`. Cấu hình mặc định giữ 68/72 khung hình, 2.916 ms. Khi chọn OMX.google.vp9.decoder, giữ 72/72 khung, mốc cuối 2.958.000 µs, thời lượng 2.999 ms. [PR sửa WebM](https://github.com/Nguyen-Phi-Long-702/Zexen/pull/7) xếp các decoder video Goldfish sau lựa chọn khác, giữ thứ tự codec âm thanh.

[CI của PR](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52239836597) tại `87a2318` qua lint, 9/9 unit test và build release. [Gói thử](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52239925872) đối chiếu mã Android với commit này và chọn track theo MIME video để đếm khung. SHA-256 APK khớp bản cài `8ecd2114a069d3271c7d9083f836c9124b81aef94853be3e462433a5164bb8b0`. Các lượt sau dùng lựa chọn decoder của ứng dụng.

- [WebM VP9](android/video-frames-vp9.png) giữ 72/72 khung, mốc cuối 2.958.000 µs, xuất H.264 SDR 640 × 360, 2.999 ms, không tiếng, moov đến byte 1.925. MP4 1.019.350 byte, SHA-256 `3f14b5d95d904e77b04162ccfdf2263a8aaacd2aea53184e72a6d24527db5f7b`. JPEG 25.423 byte ở 1 giây, SHA-256 `18034197cd83b4f97d31da928a738177034ff94a147b9650abdc70b968c18477`.
- H.264 silent.mp4 giữ 72/72 khung và 3 giây. MP4 1.170.271 byte có SHA-256 trùng lượt sau sửa H.264. JPEG 22.835 byte.
- WebM VP9 320 × 240 giữ 24/24 khung, mốc cuối 958.000 µs. MP4 H.264 SDR 999 ms, 555.630 byte, moov đến byte 1.091. JPEG 14.250 byte trích tại 499.500 µs.
- Clip dọc có AAC giữ 120/120 khung, mốc cuối 4.958.333 µs. Đầu ra 720 × 1280, rotation 90°, 5.000 ms, 1.670.760 byte, moov đến byte 5.434. JPEG 63.020 byte.
- Clip 60 giây giữ 1.440/1.440 khung, mốc cuối 59.958.333 µs. MP4 320 × 180, 60.000 ms, 10.501.569 byte, moov đến byte 17.968. JPEG 11.065 byte.
- Xuất lại clip 60 giây rồi xác nhận bỏ khi đã có MP4 dở 1.605.972 byte. Lúc 13:43:57, Transformer và ExoPlayer ghi Release, dịch vụ quản lý tài nguyên Android ghi removeResource cho cả hai codec của tiến trình. Thư mục xuất đã xóa, cache vẫn trống sau khi về màn chọn. SHA-256 nguồn trước và sau trùng nhau.

### APK sau khi sửa WebM

- [CI main](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52241025655) và [lượt ký](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52241545812) tại `87a2318` qua lint, 9/9 unit test và build release. Trước khi ký có ba APK còn hạn. Bản sao ngoài Git `Zexen-14fd781.zip` khớp SHA-256 `6ba9f12def86599a3c4b41e57723084e82ab651e8bc5b17819a7f4d6e0ac85aa` với GitHub trước khi xóa artifact cũ nhất `17998678775`. Đã xác nhận còn hai bản cũ.
- [ZIP có thời hạn](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52241545812/artifacts/18028048924) khớp SHA-256 `b726d167c952b2cb1dd22918ede9a3c680c5afaad9ad914a4f25287358e4ee73`. Kiểm chữ ký v2, v3 và chứng thư thành công. APK 13.895.460 byte, SHA-256 `474a5d9ba1ee49da3a8f766960b145817427c38175c8a373e3ce1e07c436c362` khớp CI, bản tải và base.apk sau cài đè từ `abc6807`. Version 1.0 (2), min 26, target 35. Bắt đầu mở được Đăng nhập với email, mật khẩu và nút Google. Không nhập thông tin đăng nhập.
- Đã gỡ gói thử sau khi kiểm SHA-256. PR thử đóng không hợp nhất. Hai PR sửa decoder đã vào main bằng fast-forward. Mã đo và workflow thử chỉ ở nhánh thử.

### Bàn giao và giới hạn

- Cặp tệp tổng hợp rotate90.mp4 sau sửa H.264 lưu ngoài Git trong `Xuat-8e07493`. Đã kiểm SHA-256 của bản sao với máy ảo. MP4 `2557dca326558ca040717800799da775ef27ce9c75c17603e9e48b3bd90fa6c3`, JPEG `b2222d9ac980252d555860e0cb7e7271d168850239d09c4eee87461028bd6ba8`. Ảnh bìa 360 × 640 hiện mốc 1 giây.
- Kiểm lại [lỗi không hỗ trợ ở chế độ tối](android/video-unsupported-dark.png) trên gói thử của `8e07493`. Chữ và nút chọn lại rõ, biểu tượng thanh trạng thái hệ thống có độ tương phản thấp. Đã trả máy về chế độ sáng.
- Clip tổng hợp và cặp tệp đã đo dùng cho PoC kế tiếp. Bản chính chỉ chuẩn bị tại máy sau đăng nhập. Chưa chạy proxy, xác minh server, Range, CDN, upload hay publish. Không coi fast-start tại máy là bằng chứng server đạt. Chưa chuyển ngày.
- **Ngày 7 chưa đủ bằng chứng nghiệm thu.** Không đăng nhập theo chỉ định nên chưa đi từ phiên hợp lệ đến màn media trên bản ký. Chưa so ảnh cùng trạng thái với demo đã kết xuất. Kiểm tra trên Pixel 4 giả lập theo yêu cầu. Tệp biên dùng hộp đệm, lỗi ghi dùng bộ nhớ ảo, nguồn không khai báo độ dài dùng pipe nội bộ. Chưa kiểm phân vùng đầy thật, URI của dịch vụ cloud thật hoặc thiết bị thiếu Photo Picker để quan sát tự chuyển sang ACTION_OPEN_DOCUMENT.
- Mẫu gốc lưu ngoài repo, có thể dùng lại để kiểm hiệu năng và tương thích. Duy trì trạng thái chờ T03/G04 cho đến khi có bằng chứng tương ứng. Không mở tester.

## Ngày công 8 · Đặt chỗ và chuyển tiếp video có xác thực

Ngày 28/12/2026, giờ Việt Nam. Bắt đầu từ `main` sạch tại `a43b970`, trùng GitHub. Đã đẩy nhánh `feat/tai-video-qua-proxy` và mở [PR #8](https://github.com/Nguyen-Phi-Long-702/Zexen/pull/8) ở trạng thái nháp. Sau khi được duyệt, áp migration trên Supabase Zexen và thử một cặp tệp từ nhánh kiểm chứng trong kho riêng trước khi merge.

### Đầu vào và phạm vi

- Đã đối chiếu SHA-256 của hai tệp trong `Xuat-8e07493` với kết quả Ngày 7 ở trên. Video 1.172.565 byte và ảnh bìa 22.588 byte. Một lần gửi cần giữ 1.326.225 byte gồm 65.536 byte dự phòng cho mỗi lời gọi. Số byte đã truyền được đối soát riêng bên dưới. Không đưa tệp vào Git.
- [Đối soát](../backend/migrations/006_usage.sql) và [giao dịch video](../backend/migrations/007_upload.sql) dùng chung chính sách của /ready. Review có hiệu lực tối đa 24 giờ. Ngân sách cấp cho mỗi review do người vận hành xác nhận sau khi trừ cam kết còn treo. Chưa có review thì cả hai quyền đóng. Không dùng số từ fixture để mở dịch vụ.
- [POST tải video](../backend/internal/modules/videos/upload.go) kiểm phiên, thông báo theo phương thức đăng nhập, hạn mức và chỗ trống. [Bộ đọc multipart](../backend/internal/modules/videos/multipart.go) chuẩn hóa NFC, kiểm fingerprint, hash và số byte thực. [Bộ chuyển tiếp](../backend/internal/lib/cloudinary/upload.go) dùng HTTPS trực tiếp và [xác thực phía server](https://cloudinary.com/documentation/authentication_signatures) để kiểm soát pipe, số byte và hủy. Chỉ dựng phần bao multipart trong bộ nhớ. Không nhận URL từ client hay trả URL của tài sản chưa xác minh.

### Bằng chứng trên cloud

GitHub Pro trước CI hiển thị compute 0,04/18 USD, lưu trữ 0/2 GB, chi phí phải trả của Actions 0 USD. [Workflow backend](../.github/workflows/backend.yml) dùng Ubuntu 24.04 x64, Go 1.24.13, không lưu artifact. PostgreSQL 16 trên runner dùng pgvector 0.8.2 và các bảng Auth giả lập tối thiểu. Không có thông tin đăng nhập của nhà cung cấp trong job.

| Bằng chứng | Kết quả và giới hạn |
|---|---|
| [Lượt đầu](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52245191449) và [lượt kế](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52245551640) | Gói pgvector 0.6.0 thiếu l2_normalize. Biên dịch 0.8.2 thiếu clang-19. Ghim commit của 0.8.2 và bỏ tạo bitcode LLVM trên runner. [Chạy lại](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52245927322) qua cả hai tệp SQL. |
| [Lint](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52246197664) và [bản sửa](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52246434810) | Viết lại điều kiện MIME theo cảnh báo QF1001. Bản sửa qua lint, vet, race, SQL và build. |
| [Bản 44a1203](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52246765863) | Qua lint, vet, race, SQL, build và smoke khi chưa cấu hình DB. Máy chủ TLS thử nghiệm không trả lời, kết thúc sau 20,01 giây. Luồng đọc bị chặn ngắt sau 30,03 giây, goroutine gửi đã thoát trước khi ghi lỗi. Sáu lượt đầu có thời gian log lần lượt khoảng 86, 86, 95, 32, 115 và 120 giây. Không dùng thời gian log thay số phút tính phí trên dashboard. |
| [SQL hạn mức](../backend/tests/usage.sql) và [SQL video](../backend/tests/upload.sql) | Kiểm quyền, thiếu hoặc hết hạn review, ngưỡng credit, pause riêng, notice cũ, phiên sai, slot, FK, fingerprint, inventory, lỗi lặp không đếm lại, cleanup, retry, ACK thất lạc và thu hồi phiên. Các giao dịch kiểm thử rollback. Nhánh retry đặt cờ resolved bằng fixture, chưa có worker dọn thật. |
| [Kiểm thử API](../backend/cmd/api/main_test.go), [luồng tệp](../backend/internal/modules/videos/upload_test.go) và [HTTP lưu trữ](../backend/internal/lib/cloudinary/upload_test.go) | Thiếu bearer trả 401. Với RPC và provider mô phỏng, hai thứ tự hợp lệ dừng ở PROCESSING. Thiếu ảnh, cắt thân, part dư, sai digest, lỗi provider và hủy gọi nhánh lỗi. Replay sai không tạo cleanup. Giới hạn phản hồi provider 2 MiB. |

Lượt riêng `52250670923` tại `8983c16` chạy `TestTotalDeadline` với bộ phát hiện race trên backend `f6c134d`. Phiên và RPC được mô phỏng ở nhánh replay, không gửi đến Cloudinary. Cứ 8 giây gửi 65.536 byte, hoàn tất 22 khối trước khi handler trả 504 UPLOAD_TIMEOUT sau 180.003 ms. Toàn bài thử kết thúc sau 184 giây khi bên ghi thoát ở nhịp kế tiếp. Số đo heap trước và sau là 1.004.280 và 1.402.544 byte, chưa đo đỉnh bộ nhớ.

### Đối soát tài khoản sau khi đăng nhập lại

Lúc 14 giờ 28–30 ngày 28/12/2026, giờ Việt Nam. Chỉ ghi số tổng hợp từ dashboard, không ghi định danh tài khoản, khóa hoặc URL tài sản.

| Dịch vụ | Số liệu quan sát |
|---|---|
| Cloudinary | Plan Details hiển thị Free, 0 USD, 0,16/25 credit (0,64%). Usage Reports chọn Last 30 days, 0 transformation, 0 KB bandwidth, 161,43 MB storage. Đây là số làm tròn trên giao diện. |
| Supabase | Free, egress 0,05/5 GB, DB 28/500 MB, 7/50.000 MAU. SQL Editor trên Zexen lúc 07:29:48 UTC xác nhận có session_user_info và get_runtime_policy. Trước migration có 0/4 bảng media, 0 tài khoản Auth, 0 hồ sơ ứng dụng, 0 phiên ứng dụng và 0 lời mời. |
| Render | Hobby, 631,23/750 giờ Free, 72 MB/5 GB bandwidth, 16/500 phút pipeline. Dự toán tháng 0 USD. |
| GitHub | Actions hiển thị 0 USD phải trả, compute 0,04/18 USD, storage 0/2 GB. [CI tại f6c134d](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52247159153) đạt cả 22 ca con TestUploadFlow, kiểm TLS 20,02 giây và idle 30,01 giây, hai bộ SQL rollback và build Go 1.24.13. |

Một cặp tệp gốc có 1.195.153 byte. Dự toán riêng lần tải này khoảng 0,0032 credit gồm 0,001195153 cho lưu trữ theo GB thập phân và 0,002 cho hai lần xử lý. Chưa gồm phát, tạo bản dẫn xuất, gửi lại hoặc lưu lượng bên ngoài. Mức ước tính này chưa cấp quyền tải.

### Kiểm chứng với dịch vụ thật

- Đã thử migration 006–007 cùng hai bộ SQL trong một giao dịch trên Supabase Zexen. Sau rollback có 0 bảng media. Áp hai migration và kiểm lại có 4 bảng, cả 4 bật RLS và không cấp quyền đọc, ghi trực tiếp cho anon hay authenticated. Ban đầu cả hai cờ đều đóng.
- [API usage của Cloudinary](https://cloudinary.com/documentation/admin_api#usage) cập nhật định kỳ. Lượt riêng `52249207977` đọc được Free, 0,17/25 credit, 177.495.689 byte lưu trữ, 0 byte truyền, 0 transformation. Đọc lại lúc 07:41:40 UTC trước khi gửi vẫn cùng số liệu. Cửa sổ 30 ngày được tính từ đầu 28/11 đến trước 28/12 UTC theo ngày cập nhật cuối 27/12. Đã ghi snapshot, dự báo thận trọng 0,18 credit và chỉ cấp 1.326.225 byte cùng hai lần gọi, không cấp quyền phát. Dashboard còn hiển thị 0,16 credit khi kiểm lại. Chưa suy ra mức tiêu hao thực tế từ chênh lệch này.
- Lượt đầu không đọc được thống kê dạng số nguyên, đã sửa và kiểm lại. Lượt `52249556715` dừng do 403 khi đọc tệp nháp, chưa tạo phiên. Lượt `52249887615` tại `1773b46` của kho riêng dùng quyền chỉ đọc, nhận từng tệp qua liên kết tạm, xác minh hai SHA-256 và build backend `f6c134d` trên runner GitHub. Supabase Auth, PostgREST và Cloudinary là dịch vụ thật. Bản thử không chạy trên Render.

| Kiểm tra | Kết quả |
|---|---|
| Phiên và hạn mức | Thiếu token nhận 401 INVALID_TOKEN. Đăng ký qua lời mời nội bộ nhận 201. Trước đối soát, POST nhận 503 DEMO_BUDGET_PAUSED và retryable=false. Sau đối soát, /ready của bản thử nhận 200 với quyền tải mở và phát đóng. |
| Tệp thật | Gửi ảnh trước video, nhận 202 sau 7.978 ms và có Retry-After. Cloudinary trả MP4 H.264 360 × 640, 3 giây, 1.172.565 byte và JPEG 360 × 640, 22.588 byte. Hai public ID khớp intent và đều có version dương. |
| Replay và xung đột | Cùng khóa và nội dung nhận lại 202 với cùng kết quả. Đổi một byte nhưng giữ digest nhận 422 INVALID_FILE. Đổi caption nhận 409 IDEMPOTENCY_CONFLICT. Sau cả ba lần kiểm lại chỉ có một request, một attempt, hai lần gọi và 0 job dọn tài sản hợp lệ. |
| Đối soát DB | Cùng chủ và đúng cặp request–video, cả hai ở PROCESSING. Không có URL trên video. Ledger và attempt cùng ghi 1.196.295 byte, gồm 1.195.153 byte tệp và 1.142 byte phần bao multipart. Không cộng lại khi replay. |

### Đóng thử nghiệm và bàn giao

Đã đóng hai quyền bằng RPC. /ready của Render cũ đổi từ 200 sang 503 vì chỉ nhận version unreviewed, ngay cả khi review UUID đã đóng. Đã lưu phiên bản, thời điểm và cờ của review đã kết thúc trong `provider_snapshot.closed_poc_review`, đưa nhóm chính sách thử về NULL trong giao dịch có khóa, giữ nguyên số đo và ledger. [Render ready](https://zexen.onrender.com/api/v1/ready) trả lại ready với version unreviewed, cả hai cờ false và TTL 60 giây. Chỉ ghi review tiếp theo sau khi xác nhận bản mới đã chạy trên Render.

Đã thu hồi phiên ứng dụng của tài khoản email tổng hợp, kiểm lại 0 phiên ứng dụng đang mở, số dư cấp cho lần thử còn 0 byte và 0 lần gọi. Giữ chủ thử và hai tài sản để xác minh tiếp. Đã gỡ 9 Actions Secrets tạm và bản nháp riêng chứa bản sao hai tệp. API và giao diện GitHub xác nhận 0 secret trong kho riêng, chi phí Actions phải trả 0 USD tại lần kiểm sau upload. Dùng khóa dịch vụ sẵn có, không tạo khóa mới.

### Triển khai và kiểm tra chính sách trên Render

- Trước merge, GitHub Actions còn trong hạn mức (0,10/18 USD compute, 0/2 GB lưu trữ, 0 USD phải trả). Render Hobby dùng 633,45/750 giờ Free, 72 MB/5 GB và 16/500 phút, dự toán 0 USD. Supabase Free dùng 0,028/0,5 GB DB, 0,047/5 GB egress và 8/50.000 MAU.
- [CI của PR](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52251332125) đạt tại `3e72699`. Merge lúc 16 giờ 22 phút 43 giây vào [a030fab](https://github.com/Nguyen-Phi-Long-702/Zexen/commit/a030fabd2988df206362574676560b5f64de66a1), cùng nội dung với đầu PR. [CI backend trên main](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52265321785) đạt. Render báo Auto-Deploy, Live sau 49,1 giây và commit triển khai thành công khớp đủ SHA của bản merge.
- Trước khi ghi chính sách, bản mới trả ready với `unreviewed` và cả hai quyền đóng. Lúc 09:26:21 UTC, gọi `record_usage_review(provider_snapshot, false, false)` trên Supabase Zexen với khóa giao dịch và điều kiện kiểm tra đúng ngày, số đo và số dư. Giữ nguyên snapshot lúc 07:41:40 UTC, bản lưu review cũ, 1.196.295 byte và 2 đơn vị xử lý. Số dư còn 0 byte và 0 lần gọi.
- [Health](https://zexen.onrender.com/api/v1/health) trả `ok`. Hai lần đọc [readiness](https://zexen.onrender.com/api/v1/ready) đều trả `ready` với cùng UUIDv4 như `get_runtime_policy()` trên Supabase, `upload_allowed=false`, `playback_allowed=false` và `lease_ttl_seconds=60`. Không gửi lại tệp hay cấp thêm hạn mức.

Chốt phạm vi PoC Ngày 8. Bàn giao một video và ảnh bìa đã đối chiếu với Cloudinary. Yêu cầu tải và video cùng ở `PROCESSING`, chưa công bố URL. Giữ đóng cả hai quyền cho đến khi có quyết định cấp hạn mức mới.

### Giới hạn bằng chứng

- Lỗi provider, đứt luồng và cleanup đã thử qua mô phỏng HTTP và fixture SQL rollback. Không cố tạo lỗi Cloudinary thật ngoài cặp tệp được cấp phép. Chưa đo deadline qua proxy Render. `spent_bytes` đếm payload mà HTTP transport đọc, chưa chứng minh phía nhận đã nhận đủ khi mất kết nối.
- Không sửa giao diện hay APK. Giữ nguyên PROCESSING cho Ngày 9. Chưa có bằng chứng server validator, Range, playback, publish, worker dọn thật hoặc đối soát sau crash. T03/G04 còn mở.

## Ngày công 9 · Xác minh bản gốc, công bố và phục hồi tải video

**Chưa đủ bằng chứng nghiệm thu T03/G04.** Ngày 28/12/2026, bắt đầu từ `main` sạch tại `19504c8`. [PR nháp #9](https://github.com/Nguyen-Phi-Long-702/Zexen/pull/9) trên nhánh `feat/xac-minh-va-cong-bo-video`. Chưa merge hay triển khai Render. Đã áp migration trên Supabase Zexen. Hai quyền tải và phát đều đóng khi kết thúc.

### Kiểm chứng trên runner

[CI bản aec0d85](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52277221916) đạt trên Ubuntu 24.04 x64, Go 1.24.13. Đã kiểm module, lint, vet, test với race detector, PostgreSQL 16 biệt lập, build và smoke. [Lượt trước](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52275275027) dừng ở typecheck vì dùng hai biến khi lặp qua slices.Chunk. [Bản sửa](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52275555211) đã chạy được bài đo.

| Đầu ra | Kết quả và giới hạn |
|---|---|
| [Bản gốc trên CDN](../backend/internal/lib/cloudinary/inspect.go) và [parser MP4](../backend/internal/lib/cloudinary/mp4.go) | TestMP4 và TestInspect đạt với box và HTTP mô phỏng. URL HTTPS dựng từ cloud đã cấu hình, public ID và version của hai tài sản. Không theo redirect. Range đầu tối đa 1 MiB trong 5 giây. Kiểm 200 bỏ Range, 206 sai offset, thiếu header, thiếu byte và redirect. Từ chối moov muộn, box tràn, cắt, thiếu, quá sâu hoặc quá 4.096 box, HDR và màu không xác định. Có ca xoay, không tiếng, AAC và codec không khớp. |
| [Tải và gửi lại](../backend/internal/modules/videos/upload.go) | Cả 28 ca con TestUploadFlow đạt với RPC và lưu trữ mô phỏng. Hai thứ tự tệp hợp lệ qua bước xác minh. Part lạ trước và sau tệp, hash sai hoặc cắt thân không công bố. Replay sai không gửi lại, không tạo cleanup cho tài sản cũ. TestUploadIdle ngắt sau 30,02 giây. |
| [Giao dịch công bố](../backend/migrations/008_publish.sql) và [trạng thái](../backend/internal/modules/videos/status.go) | [SQL rollback](../backend/tests/upload.sql) kiểm cùng khóa, xung đột, FAILED đã đối soát nhận attempt mới, không công bố thiếu bằng chứng, PUBLISHED/SUCCEEDED cùng giao dịch, video_count chỉ tăng một lần khi mất ACK. Kiểm VIDEO và AVATAR, thay avatar, khóa không tồn tại, chủ khác và phiên bị thu hồi. Chưa có API tải avatar. |
| [Dừng trước commit](../backend/internal/modules/videos/recovery_test.go) | TestRestartBeforeCommit đạt trong 1,04 giây. Dừng tiến trình con khi RPC mô phỏng đã nhận kết quả hai tệp, trước khi ghi. Tiến trình mới đọc lại với 0 lần gửi provider. SQL biệt lập kiểm lease hết, hai job theo inventory khi chưa biết version, cập nhật version đến muộn và không tăng số video. Không có lệnh xóa tài sản thật. |

### Giới hạn hai luồng và số đo

[TestConcurrentReplay](../backend/cmd/api/load_test.go) dùng hai chủ khác nhau, mỗi chủ gửi lại 1.172.565 byte video giả và 22.588 byte ảnh giả. JWT thử ký trong bộ nhớ, máy chủ HTTP và xử lý multipart chạy thật trên runner. JWKS, phiên, RPC và trạng thái hoàn tất là fixture. Không gọi Cloudinary. Cả hai POST nhận 200 sau 396,51 và 407,00 ms. Gửi trùng chủ khi đang đọc và thêm chủ thứ ba khi đủ hai luồng đều nhận 429 UPLOAD_BUSY sau 3,42 và 3,17 ms. GET khóa không có nhận 404.

| Chỉ số tại aec0d85 | Đo được |
|---|---|
| Health trong cùng tiến trình | Lần đầu 2,88 ms. Khi gửi lại, 12 mẫu có p50 0,508 ms, p95 1,554 ms, không lỗi hoặc timeout. |
| RSS và bộ nhớ Go | Lớn nhất trong 12 mẫu, đơn vị byte, RSS 52.228.096, HeapAlloc 4.309.256, HeapInuse 5.439.488, StackInuse 786.432. |
| GC và lập lịch | NumGC 1, PauseTotalNs 438.395 ns, tăng 438.395 ns so với đầu cửa sổ. 23 goroutine trong mẫu, 16 sau khi hai luồng kết thúc. Histogram scheduler tăng 259 mẫu, cận trên p95 là 0,114688 ms. |

Các số trên gồm chi phí race detector và máy khách thử trong cùng tiến trình. Không suy ra đỉnh RSS Render, thời gian DB/provider, chi phí tải thật hay khả năng chạy đồng thời với feed và lexical.

### Dịch vụ thật và Pixel 4

- Trước thử nghiệm, GitHub Pro báo Actions 0 USD phải trả, compute 0,10/18 USD, lưu trữ 0/2 GB. Supabase Free báo 28/500 MB DB, egress 0,05/5 GB, 8/50.000 MAU. Cloudinary Free báo 0,16/25 credit, 161,43 MB lưu trữ, 0 KB băng thông và 0 transformation trong 30 ngày. Số làm tròn trước thử không xác định chi phí thực tế của lượt phát.
- Trước migration, Supabase có đúng một request PROCESSING đã hết lease, 0 phiên ứng dụng còn mở và hai cờ false. Đối chiếu nguyên văn migration với commit `11dd0f2` sau [CI](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52274871484). Sau áp, complete_upload và get_upload_status đều cho service_role thực thi, từ chối anon và authenticated. Giữ nguyên cặp tài sản cũ, không công bố bằng token đã hết hạn.
- Đối chiếu public ID và version của video và JPEG trong Media Library với inventory của hai SHA-256 từ Ngày 7. Video H.264 360 × 640 dài 3 giây, ảnh 360 × 640. Metadata đã lưu có trường codec âm thanh rỗng. Bản sửa chấp nhận trường rỗng khi MP4 không có track âm thanh và từ chối nếu thực sự có track.
- Chỉ mở phát trong hai lượt thử. Dùng snapshot lúc 07:41:40 UTC còn hiệu lực, 0,17 credit theo API, dự báo thận trọng 0,25 credit. Giữ 0 byte và 0 lần gọi tải thêm. Trước thử, ledger ghi 1.196.295 byte và 2 đơn vị xử lý. Sau thử đã đọc lại get_runtime_policy trên Supabase, upload_allowed=false, playback_allowed=false, TTL 60 giây.
- Pixel 4 giả lập API 29, Google Photos qua ADB mở URL MP4 có fl_original theo đúng public ID và version. Lần đầu khởi chạy báo timeout, sau đó thấy [khung hình ở 0:00/0:03](android/cdn-start.png). Lần hai Activity mở trong 1.915 ms. [Khung hình thay đổi](android/cdn-motion.png) và [vòng chờ](android/cdn-buffer.png) xuất hiện khi bảng hướng dẫn toàn màn hình che điều khiển. MediaCodec ghi 640 × 360 xoay 90°. Chưa đo được thời gian tới khung đầu, chưa xác nhận tua tới mốc yêu cầu hoặc phát liên tục. Không thay đổi giao diện Zexen, không kiểm thử player của ứng dụng.

### Kiểm chứng bổ sung với CDN thật

- Job riêng `52288487447` tại `c8ca7d5` dùng mã backend `aec0d85` và metadata của cặp tệp đã lưu. Ngày 28/12/2026 lúc 11:48 UTC, cả hai yêu cầu trên URL MP4 có `fl_original` đều trả HTTP 206 với tổng chiều dài 1.172.565 byte. Vùng đầu 0–1.048.575 nhận header sau 600,16 ms. Kiểm tra H.264, SDR và fast-start đạt sau 721,38 ms với video không tiếng 360 × 640 dài 3 giây. Vùng cuối 1.107.029–1.172.564 nhận header sau 38,56 ms. Tổng cộng đọc 1.114.112 byte.
- Trong lượt này, quyền tải luôn đóng. Quyền phát mở riêng trong lúc đọc và được xác nhận đã đóng lúc 11:48:25 UTC. Các mốc trên đo từ runner, chưa bao gồm thời gian giải mã trên Android.

### Tải và phục hồi với dịch vụ thật

Ngày 28/12/2026, runner Ubuntu 24.04 chạy API tại `aec0d85`, thêm phép đo Go và điểm dừng ngay trước khi gửi RPC công bố. Dùng Supabase Zexen, Cloudinary Free và ba tài khoản thử với cùng cặp MP4/JPEG tổng hợp đã kiểm SHA-256. Không có ba nguồn video khác nhau. Các mã job dưới đây thuộc kho kiểm thử riêng.

| Phép thử ở `3141152`, job `52293228557` | Bằng chứng |
|---|---|
| Hai người tải đồng thời | Hai GET xác nhận UPLOADING khi mới gửi 8.192 byte mỗi yêu cầu. Người thứ ba nhận 429 UPLOAD_BUSY. Hai lượt trả 201 PUBLISHED sau 2.186 và 2.521 ms tính từ khi gửi tiếp. Tổng 5.371 ms kể cả giữ luồng. |
| Trạng thái và gửi lại | Hai chủ sở hữu GET 200, SUCCEEDED và PUBLISHED, đúng ID, không chờ dọn. Người khác GET 404. Hai replay đúng trả 200. Thay byte trả 422, thay caption trả 409, thêm part hoặc cắt cuối trả 400. |
| Tải hỗn hợp | Health và ready cùng trả 200 trong 0,82 và 229,66 ms. Trong 33 RPC, thời gian tới header lớn nhất 940.836 µs. Cận trên p99 độ trễ lập lịch 41 µs từ histogram runtime. |
| Bộ nhớ tiến trình API | Đỉnh RSS 21.052 KiB. Mẫu 100 ms đạt HeapAlloc 4.496.120 byte, HeapInuse 6.078.464 byte, StackInuse 524.288 byte, 14 goroutine, NumGC 4, PauseTotalNs tích lũy 225.109 ns từ đầu tiến trình, không có delta riêng cho hai luồng như ở phép thử replay. Đo từ lúc khởi động tới hết hai upload, không tính máy khách. |
| Dừng sau provider | Khi hai luồng đã xong, người thứ ba gửi lại. SIGKILL chặn trước complete_upload. Sau restart, GET vẫn UPLOADING, replay trả 202 kèm Retry-After. Đã đóng cả hai cờ lúc 12:18:57 UTC. |
| Dọn sau hạn giữ chỗ | Sau 250 giây, fail_upload kiểm token và ghi STALE_UPLOAD. GET xác nhận FAILED và đang chờ dọn. Đối chiếu loại, public ID theo request và token trong inventory, asset ID, version, bytes và kiểu upload với Admin API trước khi xóa theo asset ID. Tra cứu video và ảnh lần lượt trả 404 lúc 12:23:01 và 12:23:02 UTC. |
| Đối soát SQL | Khớp đúng 1 request lỗi với 2 job theo tài khoản thử, loại, public ID và version. Đánh dấu DONE và resolved trong một câu lệnh. Đọc lại 2 SUCCEEDED với 2.392.590 byte và 4 lần gọi, 1 FAILED với 1.196.295 byte và 2 lần gọi, cả 3 resolved, 2 job DONE, 0 phiên ứng dụng mở. Giữ hai bản đã công bố và cặp cũ. |

### Pixel 4 và chi phí

- Đo riêng trên Pixel_4 API 29 qua ADB. Chạy trực tiếp gói `395b14a` bị timeout rồi IOException. APK `e78f491` mất 32.802 ms để chuẩn bị và hết hạn 45 giây. Bản `363fe52` dùng SurfaceView, kiểm chữ ký trên CI và SHA-256 khớp job `52292902125`. Cùng URL canonical, MediaPlayer báo chuẩn bị sau 5.782 ms, khung hình đầu 6.084 ms, tua đến 2.000 ms trong 596 ms. Có callback hoàn tất nhưng vị trí đọc lúc đó là 100 ms, không dùng số này làm bằng chứng phát liền mạch. Đã gỡ APK thử. Không thay APK Zexen.
- Job `52292778811` dừng trước khi tải vì số đo đã đổi. Lúc 12:18:24 UTC, API báo 0,45/25 credit, 178.862.783 byte lưu trữ, 277.816.655 byte băng thông và 20 lượt xử lý. Giới hạn bổ sung 3.978.675 byte, 6 lần gọi. Sổ ứng dụng ghi thêm 3.588.885 byte và 6 lần gọi. Lúc 12:23:02 UTC, API báo 0,46 credit, 180.080.524 byte lưu trữ, cùng băng thông và 26 lượt xử lý. Job `52293228557` lỗi ở phép so sánh cuối với mốc 20, sau khi đã xác nhận xóa. Khối kết thúc thu hồi ba phiên.
- Lúc 12:26:40 UTC, job chỉ đối soát `52294587039` thấy 29 lượt xử lý và dừng vì còn so sánh đúng 26. Tách số đo tài khoản khỏi số lần tải. Giữ kiểm tra trước khi mở, kiểm tra giới hạn sau khi đóng và lưu số đo thực tế. Không chạy lại ba lượt tải.
- Job `52294882231` tại `ab75e2a` đạt, chỉ đối soát sau thử nghiệm. Lúc 12:28:29 UTC ghi nhận 0,46/25 credit, 180.080.524 byte lưu trữ, 277.816.655 byte băng thông và 29 lượt xử lý. Chênh lệch toàn tài khoản so với 12:18 là +0,01 credit, +1.217.741 byte lưu trữ và +9 lượt xử lý. Không quy ba lượt tăng thêm cho một thao tác cụ thể hoặc suy ra chi phí mỗi lượt xem từ số liệu cập nhật trễ. Đã xác nhận hai cờ false, TTL 60 giây. Gỡ 7 secret tạm, kiểm tra còn 0.

### Bàn giao

Đã kiểm chứng phạm vi PoC Ngày 9 với một mẫu, hai lượt công bố và một lượt lỗi trên runner. Dùng số đo trên cho Ngày 10–11 với giới hạn mẫu nêu trên. Có thể dùng lại bộ xác minh, adapter, inventory và GET cho Ngày 17–18. Phép dọn trên có bước SQL thủ công. Chưa có worker tự động. T03/G04 đầy đủ còn cần đo cùng feed và lexical, kiểm hủy, phát trong ứng dụng và luồng UI tích hợp. Chưa đo trên Render, chưa merge hoặc triển khai.

## Ngày công 10 · Vector từ vựng và dự báo tài nguyên

Ngày 28/12/2026, nhánh `feat/vector-tu-vung` từ `fceb9e3` sạch của [PR #9](https://github.com/Nguyen-Phi-Long-702/Zexen/pull/9). [PR nháp #10](https://github.com/Nguyen-Phi-Long-702/Zexen/pull/10) chỉ thay backend, kiểm tra và bằng chứng. Không sửa Android, đổi schema ứng dụng, mở quyền tải/phát, merge hoặc triển khai.

### Vector và truy vấn

- [Hàm Embed](../backend/internal/lib/lexical/lexical.go) nhận caption và hashtags, trả 768 số float32 của `lexical-fnv1a-v1-768` hoặc nil khi không dùng được. Đếm theo token, cộng theo thứ tự xuất hiện đầu tiên bằng float64 rồi chuẩn hóa. Mỗi lần gọi tạo bộ chuyển chữ thường riêng.
- [Dữ liệu chuẩn](../backend/internal/lib/lexical/lexical_test.go) khóa Unicode 15.0.0, NFC/NFD tiếng Việt, İ, sigma giữa và cuối từ, Deseret ngoài BMP, số, emoji, token lặp và va chạm. Hash FNV-1a so từng bit với hằng số tính độc lập trên byte UTF-8. Kiểm mọi tọa độ và chuẩn L2 với sai số tuyệt đối 10⁻⁷. `t2` và `t80` cùng bucket 235 trái dấu. Khi đếm bằng nhau phải trả nil. Kiểm thêm UTF-8 lỗi, rỗng, 767/769 chiều, norm ≤ 10⁻⁸, NaN, ±Inf và tổng bình phương tràn.
- **Supabase Zexen thật, dữ liệu tạm.** pgvector 0.8.2 ở schema `extensions`. Vector [0,0] có norm 0 và vẫn bằng 0 sau l2_normalize. [3,4] thành `[0.6,0.8]`. Trong 26 dòng tạm kiểu vector(768), AVG của zero và hai vector đối nhau đều có norm 0. Trung bình chuẩn hóa của 5 ID khác nhau cùng vector của token `nam` có norm 1. Không đưa trung bình zero vào cosine.
- Cửa sổ giả định đã lọc quyền. Materialize 22 ứng viên, loại zero, contract cũ, PENDING và FAILED. Hậu tố UUID 20 xuống 01 có khoảng cách 0, tiếp theo 21 và 22 có khoảng cách 1 và 2. EXPLAIN ANALYZE ghi Seq Scan loại 4 dòng, CTE Scan 22 dòng, Limit trả 22, planning 0,399 ms và execution 2,430 ms. Một lần đo SQL, chưa bao gồm HTTP. Rollback sau từng phép thử. [Fixture CI](../backend/tests/lexical.sql) kiểm thêm giới hạn 50 với nhiều ID đồng điểm. Không có chỉ mục ANN hoặc gọi dịch vụ embedding.

### Kiểm chứng trên runner

[CI tại d5d4d60](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52297522054/job/161735941989) đạt trên Ubuntu 24.04 x64, Go 1.24.13. Log 119,188 giây, làm tròn 2 phút. Module, lint, vet, test với race detector (96 dòng PASS kể cả ca con, đủ ba test lexical), SQL, build và smoke đạt. PostgreSQL 16 biệt lập với pgvector 0.8.2 trong extensions ghi planning 0,241 ms, execution 0,914 ms và đúng cả hai tập ID. SQL chạy rồi rollback.

[Bài đo hai luồng](../backend/cmd/api/load_test.go) dùng HTTP và xử lý multipart thật trên runner với JWKS, session và RPC giả. Hai lượt gửi lại nhận 200 sau 396,36 và 391,09 ms. Trùng chủ và luồng thứ ba trả 429. Trong cùng tiến trình, 12 lần tạo vector có p50/p95 130,534/258,224 µs. Health đầu 1,713 ms, 12 mẫu tiếp theo có p50/p95 425,583/632,090 µs. Không timeout. Cận trên p95 lập lịch 65,536 µs trên 253 mẫu.

Lớn nhất trong mẫu, tính theo byte, RSS 51.793.920, HeapAlloc 3.212.944, HeapInuse 4.456.448, StackInuse 819.200. NumGC 1, PauseTotalNs 102.693 ns, tăng 0 trong cửa sổ. 20 goroutine trong mẫu, 15 sau khi kết thúc. Số đo gồm máy khách và race detector. Không suy ra RSS Render hoặc tải mới qua provider thật cùng lexical.

### Dự báo 30 ngày và giới hạn mở demo

Dùng đúng tải Ngày 1 trong một cửa sổ trượt gồm 21 ngày hoạt động, 10 người × 5 lượt/ngày = 1.050 lượt, 50 video mới dài trung bình 15–20 giây. Không reset sau từng tuần. MB và GB thập phân. Mẫu Ngày 9 chỉ dài 3 giây, video 1.172.565 byte và JPEG 22.588 byte. Dùng nó để tính một mốc so sánh riêng. Hai mức 3 và 5 MB là mục tiêu sau xuất.

**Cloudinary Free.** Dùng một lần snapshot tài khoản Ngày 9 lúc 12:28:29 UTC ngày 28/12/2026. API báo 0,46/25 credit. Quy đổi riêng từng thành phần theo phụ lục I được (180.080.524 + 277.816.655)/10⁹ + 29/1.000 = 0,486897179 credit. Chọn số lớn hơn cho dự toán, giữ nguyên cả phần cũ trong cửa sổ để thận trọng. Chênh lệch chưa xác định, metering có độ trễ. Không cộng thêm 0,46, các snapshot trước hoặc 3.588.885 byte đã ghi trong sổ. Chưa có số đo tách từng lượt phát.

Giả định mỗi lượt đọc trọn video S byte, cộng 30% cho preload và thử phát lại, một ảnh bìa T = 22.588 byte và một avatar A = 100.000 byte, chưa trừ cache. Mỗi người tải một avatar. Thử lại qua provider thêm 5 cặp tệp và 1 avatar, đã dọn bản thừa. Mỗi lần kiểm tra video đọc đủ 1 MiB. Replay chỉ xác minh tại API không phát sinh upload mới.

| S (byte) | Lưu thêm GB | Delivery thêm GB | Xử lý thêm credit | Tổng gồm nền | Render proxy GB |
|---:|---:|---:|---:|---:|---:|
| 1.172.565 | 0,060758 | 1,786940 | 0,121 | 2,455595 | 0,066907 |
| 3.000.000 | 0,152129 | 4,281389 | 0,121 | 5,041416 | 0,167416 |
| 5.000.000 | 0,252129 | 7,011389 | 0,121 | 7,871416 | 0,277416 |
| 15.000.000 | 0,752129 | 20,661389 | 0,121 | 22,021416 | 0,827416 |

- Lưu thêm 50 × (S + T) + 10 × A byte. Delivery thêm 1.050 × (1,3 × S + T + A) + 55 × 1.048.576 byte. Processing gồm 55 × 2 + 11 = 121 lượt. Với S = 5 MB, T = 0,1 MB và A sát trần 5 MiB, cùng công thức cho 13,408022 credit. Nếu cleanup trễ phải tính cả byte còn lưu.
- Chỉ phát bản gốc. Nếu tạo thêm bản H.264 720p thì cộng dung lượng bản đó và 2 × tổng ceil(giây từng bản) / 1.000. Ví dụ 3,1 + 3,1 + 15 giây cho 0,046 credit. Làm tròn tổng chỉ cho 0,044 và thiếu chi phí. Không nhân đôi delivery khi chỉ phát một bản.
- [Fixture ngân sách](../backend/tests/usage.sql) mô phỏng cảnh báo từ 15/25, thử RPC thật trên DB biệt lập. Actual 14,999 bình thường, 15 và 19,9 cảnh báo khi forecast đúng 20. Actual 20 hoặc forecast 20,001 đóng cả hai quyền. Thiếu actual, thiếu forecast hoặc snapshot cũ 25 giờ cũng đóng. Kiểm riêng chỉ dừng upload và review hết hạn. Không thay đổi policy trên Supabase hay tạo lưu lượng để chạm trần.
- Mức 15 MB vượt 20 credit, phải dừng. Mức 3–5 MB nằm dưới ngưỡng theo giả định. **G05 vẫn chờ** số đo corpus, avatar, cache, retry, chi phí tối ưu ngoài dự kiến, usage khác và snapshot mới đã đối soát. Không quy phần chưa biết về 0. URL CDN công khai còn có thể bị dùng ngoài app. Lease không thu hồi kết nối đang mở hay khống chế toàn bộ delivery.

### Render, Supabase và Actions

- **Render Hobby.** Mốc Ngày 8 là 72 MB/5 GB, 633,45/750 giờ, 16/500 phút pipeline. Theo ledger Ngày 9, phần chênh mỗi cặp là 1.196.295 − 1.195.153 = 1.142 byte. Proxy ước tính 55 × (S + T + 1.142) + 11 × (A + 1.024) byte, trong đó 1.024 là giả định overhead avatar. Dự trù thêm 100 KB/lượt cho API và request DB, 20 MB cho gọi provider, kiểm tra, health và ready. Cộng mốc cũ cho khoảng 0,364–0,474 GB ở 3–5 MB nếu cùng kỳ. Không cộng inbound client, nội dung Range tải về hoặc video phát trực tiếp từ CDN vào outbound. Chưa đo outbound thực trên Render. Cần kiểm lại kỳ, mức dùng chung, giờ chạy và ngưỡng traffic do service khởi tạo trước mở. Đánh giá lại nếu gần 3 GB.
- **Supabase Free.** Dashboard trước thử báo Zexen 26,93/500 MB, egress 0,05/5 GB, cached 0,15/5 GB và 8/50.000 MAU. SQL đo database hiện hành 12.809.907 byte, bảng videos gồm index 163.840 byte, riêng index 147.456 byte. Dùng mốc dashboard lớn hơn, không cộng hai nguồn. Thêm 60 vector × 3.080 byte, giả định 2.100 dòng event và ledger × 2 KiB cùng 1.050 dòng khác × 1 KiB gồm phần index, tăng khoảng 5,56 MB lên 32,49 MB. Với 100 KB/lượt và 30 lần xuất DB 20 MiB, tăng 0,734 GB lên khoảng 0,784 GB egress. Chưa đo bloat, tỷ lệ nén, Auth, backup và lưu lượng khác.
- **GitHub Pro.** Trước CI, dashboard tháng 12 ghi 0,17/18 USD compute chung, 0/2 GB lưu trữ hiển thị, 1,54 USD gross được bù đủ, phải trả 0 USD. Kho ứng dụng public dùng Ubuntu x64 tiêu chuẩn. [Android đã đo](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52241545812) verify 246,50 giây và ký 11,06 giây, làm tròn riêng thành 5 + 1 phút. Giữ giả định Ngày 1 là 100 lượt Android × 15 phút và 100 lượt backend × 3 phút, cộng 10% chạy lại thành 1.980 phút public. Backup private giả định 30 × 3 phút + 3 lượt chạy lại = 99 phút [Linux x64 2 nhân](https://docs.github.com/en/billing/reference/actions-runner-pricing), dùng 0,594 USD trong hạn mức. Nếu cùng kỳ và usage khác không đổi thì 0,764/18 USD. Không coi hạn mức còn lại là riêng của dự án.
- Backend không xuất artifact. Dùng kích thước hai ZIP Android thực cho ba đợt ký, 3 × (12.967.345 × 24 + 13.015.766 × 168) = 7.493.594.904 byte-giờ. Backup giả định 30 × 20 MiB × 168 giờ = 105.696.460.800 byte-giờ nếu mỗi ngày chỉ giữ một bản thành công. Phân bổ theo giờ thực của từng kỳ. Phải cộng packet phục hồi, artifact khác và Packages trước cấp quota. Cache tính riêng. Chưa xác nhận dung lượng backup hoặc bằng chứng phục hồi.

### Bàn giao

Đạt phạm vi PoC Ngày 10 theo C08/C09/C11. Ngày 21 có thể dùng Embed, chỉ lưu READY với vector hợp lệ và đúng contract. Ngày 16/44 đối soát snapshot mới nhất với delta UTC chưa phản ánh và cam kết chưa dùng, giữ phần đã chi dù tải lỗi. Không mở lại chỉ vì sang kỳ. Phân biệt hết ngân sách upload với dừng cả phát mạng mới. Chưa đạt toàn bộ G04/G05/G07. Còn đo tải tích hợp trên host cùng feed, kiểm quyền mở lại, dữ liệu thực và chất lượng xếp hạng. Chưa mở tester.

## Ngày công 11 · Đánh giá PoC và quỹ giờ

**Chưa đủ điều kiện chuyển sang Ngày 12.** Ngày 28/12/2026, bắt đầu từ `feat/vector-tu-vung` sạch tại `77a5b55`. So với [CI của d5d4d60](#kiểm-chứng-trên-runner-1), đầu vào chỉ thêm sổ kiểm chứng. Không có thay đổi Android kể từ `87a2318`. Bản Render có bằng chứng triển khai gần nhất là `a030fab`. Không suy ra bản trên host đã có phần công bố video và lexical của nhánh này.

### Bằng chứng và quyết định theo gate

Đối chiếu §7.2, §10, §11.1–11.3, H–J của nguồn phân tích v1.6 với [backlog](backlog.md). Giữ nguyên môi trường và phiên bản tại từng liên kết. Kiểm mới gồm phục hồi SQL, dashboard, lưu và đọc lại bản mã, hai lượt công bố cùng lexical trên runner riêng và đối chiếu bản cài Pixel 4.

| Gate | Bằng chứng | Phần chờ và ảnh hưởng |
|---|---|---|
| G01 · Nguồn lực | [Dự toán còn lại](#quỹ-giờ-còn-lại) gồm dự phòng là 130–198,75 giờ. | Thiếu giờ công thực và quỹ đã chốt. Giữ mục tiêu 60 ngày có điều kiện. |
| G02 · Hạ tầng | [Go và Render Singapore](#triển-khai-và-bàn-giao), [API thật](#kiểm-tra-https-trên-dịch-vụ-thật), [tự triển khai và policy](#triển-khai-và-kiểm-tra-chính-sách-trên-render), [hạn mức](#đối-soát-hạn-mức). Đã provision, build và gọi dịch vụ trong gói hiện có. | Giữ stack cho PoC. Chưa khớp số liệu Cloudinary, chưa kiểm chứng trao đổi Google thật. Chưa phê duyệt mở rộng toàn bộ stack. |
| G03 · T01/T10/T12 | [Quyền và bypass](#kết-quả-t01-t10-và-t12-trong-phạm-vi-poc) trên 6 bảng, anon 11/11 trả 401, JWT 11/11 trả 403. [Email thật](#kết-quả-kiểm-chứng) tranh lời mời trả 201/403, tài khoản ngoài bị chặn. [Google](#kiểm-chứng-t01-t10-và-t12) có 25 ca giả lập và collision SQL. [Pixel 4](#triển-khai-và-android) chỉ đến chọn tài khoản. | Chưa có Google ID token thật, exchange, nonce, auto-link, phiên đầu và đăng nhập lại. Còn kiểm IP proxy, refresh/logout/ban đồng thời và quyền toàn catalog ở Ngày 13–15/45/58. Không mở dữ liệu thật hay mời tester. |
| G04 · T03/T10 | [Pixel 4 API 29](#pixel-4-android-10-api-29) chặn cờ PQ/HLG giả lập. [Cặp tệp SDR](#kiểm-chứng-với-dịch-vụ-thật) 1.172.565 + 22.588 byte, proxy ghi 1.196.295 byte. [Hai lượt công bố](#tải-và-phục-hồi-với-dịch-vụ-thật), [fast-start và hai Range 206](#kiểm-chứng-bổ-sung-với-cdn-thật), [tua 2.000 ms trong 596 ms](#pixel-4-và-chi-phí). | Một clip tổng hợp 3 giây, nhiều bước thử riêng, player thử ngoài ứng dụng. [Hai upload cùng API và lexical](#hai-lượt-công-bố-cùng-lexical-trên-dịch-vụ-thật) đạt trên runner, lỗi đối soát cuối job. Chưa mở rộng media. Hủy, restart, worker dọn và UI tích hợp chờ Ngày 17–20. Feed xuyên tầng và hiệu năng chờ Ngày 29/47. |
| G05 · Ngân sách | [Tải mục tiêu](#tải-dự-kiến-và-quyền-nội-dung) 10 người × 21 ngày × 5 lượt, 50 clip. [Dự báo sau tải](#hạn-mức-sau-tải-hỗn-hợp) 3–5 MB cho 6,183529–9,013529 credit, 15 MB cho 23,163529. SQL biệt lập cảnh báo từ 15, đóng khi đạt 20 thực hoặc dự báo >20, thiếu hoặc cũ cũng đóng. | Thiếu số đo kho clip đủ quyền, cache, avatar, retry và lưu lượng ngoài ứng dụng. Kiểm lại reservation, lease, pause và mở lại ở Ngày 16/44. Không cấp tải, phát hay seed. URL CDN công khai vẫn có thể tiêu quota. |
| G09 · Phục hồi | [PoC mã hóa và kho riêng](#phục-hồi-danh-tính-và-đích-lưu) giữ hai loại danh tính trong cùng DB. Đã kiểm riêng việc lưu và đọc lại 20 MiB dữ liệu tổng hợp trên GitHub Private. | Thiếu môi trường nhập độc lập, bản sao thực, packet và bằng chứng phục hồi đầy đủ. Chưa cam kết RPO hoặc vận hành liên tục. |
| G10 · T14 | [Build sạch và cache](#các-lượt-kiểm-tra-trên-cloud) 178,08 và 228,29 giây, khác bước build. [Chứng thư ổn định, APK không debug](#ký-và-cài-apk-demo). [Cài đè](#apk-sau-khi-sửa-webm) từ `abc6807` lên `87a2318`, v2/v3 và SHA-256 khớp trên Pixel 4 giả lập. | Chưa thử PR không tin cậy, Google thật, API 26 hoặc candidate cuối. Thanh trạng thái tối khó đọc từ lượt trước. Kiểm lại Ngày 48/56/58–60 và chốt vòng hỗ trợ trước phát hành. |

**Công cụ giữ lại.** [CI](../.github/workflows/backend.yml) và [Render](../backend/render-build.sh) kiểm đúng Go 1.24.13, CI dùng golangci-lint 2.5.0. [go.mod](../backend/go.mod) ghim jwx/v2 2.1.6, validator 10.27.0, x/time 0.12.0 và x/text 0.31.0. Theo rủi ro đã ghi ở §4.8, Go 1.24 hết hỗ trợ và jwx/v2 không còn bảo trì. Chủ dự án cần quyết định cách xử lý trước phát hành. Giữ bộ Android đã build gồm Temurin 21.0.10+7, Gradle 9.3.1, AGP 9.1.1, Kotlin/Compose plugin 2.2.10, BOM 2025.12.00, compile 36, target 35, min 26 và Media3 1.9.0.

**Ngoại lệ C01/§5.1/§7.2 đã được chủ dự án duyệt trong phiên.** Tiếp tục dùng [HTTPS trực tiếp tới Cloudinary](../backend/internal/lib/cloudinary/upload.go) thay cho yêu cầu SDK Go v2. Giữ chữ ký phía server, giới hạn byte, pipe có backpressure, deadline, hủy hai chiều, đối soát inventory và kiểm bản gốc trước công bố. Không suy ra đã kiểm SDK.

### Hai luồng và truy vấn vector

- [Runner Ubuntu 24.04, d5d4d60](#kiểm-chứng-trên-runner-1) chạy [hai replay multipart](../backend/cmd/api/load_test.go) với race, JWT thử, JWKS và RPC giả. Hai lượt 200 trong 396,36 và 391,09 ms, trùng chủ hoặc lượt thứ ba 429. Health đầu 1,713 ms. Trong 12 mẫu tiếp, health p50/p95 425,583/632,090 µs, lexical 130,534/258,224 µs, không thấy lỗi hay timeout. Histogram lập lịch 253 mẫu, cận trên p95 65,536 µs.
- Cùng tiến trình có cả máy khách. Cực đại mẫu RSS 51.793.920 byte, HeapAlloc 3.212.944, HeapInuse 4.456.448, StackInuse 819.200 byte. NumGC 1, PauseTotalNs 102.693 ns, delta 0 ns. Có 20 goroutine trong mẫu và 15 sau thử. Chưa kết luận về rò goroutine khi hủy.
- [Runner với Supabase và Cloudinary thật](#tải-và-phục-hồi-với-dịch-vụ-thật) ở `aec0d85` chưa có lexical. Hai lượt 201 sau 2.186/2.521 ms từ khi gửi tiếp, lượt thứ ba 429. Health/ready 0,82/229,66 ms, 33 RPC tối đa 940.836 µs tới header, RSS đỉnh 21.052 KiB. [Timeout riêng](#bằng-chứng-trên-cloud) trên mô phỏng đạt mốc kết nối 20,01 giây, idle 30,03 giây và tổng 180.003 ms. Chưa có phân vị đủ mẫu cho upload thật, delta GC cùng cửa sổ trên host hoặc deadline qua proxy Render.
- [Exact cosine](#vector-và-truy-vấn) trên Supabase, pgvector 0.8.2, lọc còn 22/26 dòng tạm, đúng thứ tự kể cả đồng điểm, execution 2,430 ms một lượt. Dùng lại `lexical-fnv1a-v1-768` và chỉ nhận READY đúng contract, vector hữu hạn khác zero. Chưa đo feed, quyền thật hay chất lượng xếp hạng G07.

### Hai lượt công bố cùng lexical trên dịch vụ thật

Kho Private, nhánh `poc/tai-cung-vector`, commit `90fd1a1`, lượt `52315795223`, job `161797605405`. Ubuntu 24.04, Go 1.24.13, nguồn API `d5d4d60` đã kiểm SHA và module. Thêm bộ đo trong bản biên dịch trên runner. Supabase Auth, RPC, Cloudinary và CDN thật. Client Python mô phỏng hai người gửi cùng cặp SDR tổng hợp từ PoC trước, kiểm byte và SHA-256 bản gốc. Không deploy lên Render.

**Hai lượt công bố đạt, job thất bại khi kiểm quota sau tải.** Hai tài khoản email đăng ký 201. Giữ mỗi kết nối sau 8.192 byte đến khi cả hai cùng UPLOADING, sau đó gửi tiếp 32 KiB mỗi 25 ms. Hoàn thành 12 lần gọi health và 12 lần Embed 768 chiều trong tiến trình API trước khi hai client nhận xong phản hồi. Hai lượt 201 PUBLISHED sau 2.901 và 3.057 ms tính từ lúc gửi tiếp. Tổng cửa sổ gồm chờ và thăm dò là 9.335 ms. Chủ sở hữu đọc đúng trạng thái SUCCEEDED, PUBLISHED, không chờ dọn ở cả hai lượt. Đọc chéo trả 404.

| Phép đo | Số mẫu | p50 | p95 | Tối đa |
|---|---:|---:|---:|---:|
| Health (µs) | 12 | 744 | 944 | 944 |
| Lexical (ns) | 12 | 38.101 | 107.220 | 107.220 |
| RPC tới header (µs) | 23 | 1.020.317 | 1.083.524 | 1.089.369 |
| Upload tới header (µs) | 4 | 844.423 | 4.007.805 | 4.007.805 |
| Range tới header (µs) | 2 | 103.903 | 125.636 | 125.636 |

- Health đầu 1.113 µs, ready 200 trong 1.050,99 ms. Độ trễ lập lịch có 691 mẫu, cận trên p95 là 14,336 µs. Không thấy lỗi vận chuyển. Mẫu nhỏ, p50 lấy trung vị dưới và p95 lấy hạng làm tròn lên. Các mốc tới header bao gồm lúc chờ gửi thân request. Không suy ra phân vị ổn định hoặc deadline qua proxy.
- RSS cao nhất từ khi mở tiến trình là 20.272 KiB. Lấy mẫu mỗi 50 ms trong cửa sổ tải, đỉnh HeapAlloc 4.427.584 byte, HeapInuse 5.857.280, StackInuse 491.520, NumGC 5, PauseTotalNs 183.413 ns. Tăng 3 GC và 110.076 ns dừng. Goroutine đầu/cuối 3/3, tối đa 16. Chưa kiểm rò khi hủy hay tải dài.
- SQL Editor ngày 28/12/2026 lúc 14:21:55 UTC có 2 video đã công bố, hai quyền đóng, 0 phiên hoạt động, 0 lượt đang tải. Cấp 2.652.450 byte và 4 lần gọi cho phép đo. Lúc 14:32:25, sổ tăng từ 4.785.180 lên 7.177.770 byte và từ 8 lên 12 đơn vị, đúng 2 × 1.196.295 byte. Có 4 video đã công bố, 0 lượt đang tải, 0 phiên hoạt động và hai quyền đóng. Lúc 14:32:44, đối chiếu riêng hai lời mời đã dùng thấy 2 phiên ứng dụng đã thu hồi và 2 lượt SUCCEEDED khớp video PUBLISHED, đúng cỡ MP4/JPEG. Giữ hai bản thử theo quyết định chủ dự án.

### Đối soát hạn mức

Đọc dashboard khoảng 19:51–19:56 và kiểm lại Google sau 20:01 ngày 28/12/2026 giờ Việt Nam. Chỉ ghi số tổng hợp. Không thêm thẻ, bật thanh toán, nâng gói hoặc tạo dự án.

| Nguồn | Quan sát và quyết định |
|---|---|
| GitHub Billing và Payment information | Pro giảm còn 0 USD/tháng, chưa thêm phương thức thanh toán. Tháng 12, Actions hiển thị phải trả 0 USD, compute dùng 0,17/18 USD, storage hiển thị 0/2 GB có thể làm tròn. [Dự trù CI](#render-supabase-và-actions) gồm 1.980 phút public, 99 phút private tương đương 0,594 USD trong allowance, tổng compute giả định 0,764/18 USD nếu cùng kỳ và usage khác giữ nguyên. |
| Render Billing | Hobby, không có thẻ, dự toán 0 USD. Free dùng 637,42/750 giờ, pipeline 16/500 phút, outbound 72 MB/5 GB gồm 55 MB do dịch vụ khởi tạo và 17 MB HTTP. Còn 112,58 giờ dùng chung trong kỳ, chưa bảo đảm đủ 3 tuần. |
| Supabase Projects và Billing | Free giới hạn trong gói, chưa có hóa đơn. Tổng quan hiển thị DB 28/500 MB, egress 0,05/5 GB, 8/50.000 MAU. New project báo đã chạm trần 2 dự án. Không đụng dự án khác. |
| Cloudinary Home và Usage Reports | Free, giao diện 30 ngày ghi 0,16/25 credit, 161,43 MB storage, 0 KB bandwidth, 0 transformation. Khác [API 12:28:29 UTC](#pixel-4-và-chi-phí) ghi 0,46 credit và 29 lượt xử lý. Kiểm lại lúc khoảng 20:56, báo cáo 7 ngày hiển thị từ 21 đến 27/12, chưa bao gồm ngày tải 28/12. Chưa quy được toàn bộ chênh lệch về kỳ đo. Đã thay nền dự toán cũ bằng [số liệu sau tải](#hạn-mức-sau-tải-hỗn-hợp). |
| Google Cloud và Auth Platform | Billing của Zexen xác nhận không liên kết tài khoản thanh toán. Audience hiển thị External, Testing, 0 người dùng thử và 0 người dùng khác trên trần 100, khớp [Ngày 6](#môi-trường). Chưa dùng tài khoản Google để đăng nhập ứng dụng. |
| Xác nhận cũ | [Điều kiện không thẻ](#hạn-mức-bàn-giao-cho-ngày-10) của Supabase và xác nhận chủ tài khoản Cloudinary từ Ngày 2. Chưa xác minh lại riêng hai trường phương thức thanh toán này trong phiên. |

### Hạn mức sau tải hỗn hợp

Cloudinary Free 25 credit, API toàn tài khoản, 28/12/2026. Lượt đọc lại `52316354590`, job `161799512202`, commit `e507c54` chỉ GET usage, HTTP 200. Không gửi thêm media, không chạy lại job tải.

| UTC | Credit | Storage (byte) | Bandwidth (byte) | Xử lý |
|---|---:|---:|---:|---:|
| 14:31:41 trước tải | 0,46 | 181.253.089 | 277.816.655 | 32 |
| 14:32:17 sau đóng | 1,51 | 181.253.089 | 1.411.757.260 | 34 |
| 14:34:04 đọc lại | 1,52 | 181.253.089 | 1.411.757.260 | 36 |

- Lượt cuối báo 1.453 request, 70 tài sản, `last_updated` 27/12. Giữ cách tính cửa sổ 30 ngày có điểm cuối 00:00 UTC 28/12. Các bộ đếm vẫn thay đổi trong ngày. Mốc sau tải vượt chặn riêng của phép thử (dưới 1 credit, tối đa 300.000.000 byte băng thông). Job dừng ở kiểm tra credit sau khi đóng quyền, khối kết thúc thu hồi phiên. Số tăng 1.133.940.605 byte băng thông toàn tài khoản chưa giải thích được bằng hai lượt tải. Storage hiển thị chưa đổi. Không gán chênh lệch cho Zexen hay suy ra chi phí một lượt xem.
- Tính lại [kịch bản 30 ngày](#dự-báo-30-ngày-và-giới-hạn-mở-demo) với nền lớn hơn giữa 1,52 và (181.253.089 + 1.411.757.260)/10⁹ + 36/1.000 = 1,629010349 credit, thay nền cũ đúng một lần. Clip mẫu, 3 MB, 5 MB, 15 MB lần lượt cho 3,597708, 6,183529, 9,013529 và 23,163529 credit. Đây là giả định tĩnh, chưa bảo đảm phần dùng chung, độ trễ cập nhật hoặc delta chưa phản ánh. Mức 15 MB vượt 20. Chưa cấp ngân sách cho bất kỳ kịch bản nào.
- Ghi qua RPC bản đo mới nhất cùng dự báo 5 MB và `reconciled=false` thay bản trước tải. Đọc lại 14:35:16 UTC xác nhận 1,52 thực, 9,013529 dự báo, cả hai cờ false, còn 0 byte, 0 lần gọi và 0 phiên ứng dụng hoạt động. Chỉ xem xét mở lại sau khi khớp đúng kỳ, phân tách lưu lượng và tính phần phát sinh chưa được phản ánh.
- Trước thử, Supabase Free hiển thị 28/500 MB, egress 0,05/5 GB, 11/50.000 MAU. GitHub Pro tháng 12 trước và sau là 0,18 rồi 0,20/18 USD compute, storage hiển thị 0/2 GB. Hai job 84 và 5 giây, làm tròn 2 + 1 phút Linux x64 tương đương 0,018 USD trong gói, không lưu artifact. Actions hiển thị 1,60 USD được bù đủ, phải trả 0 USD. Cộng dự trù 99 phút private còn lại vào mức dùng chung mới cho 0,794/18 USD nếu cùng kỳ. Đã gỡ 7 secret tạm, API kho riêng trả 0 secret và mỗi workflow chỉ chạy một lần.

### Phục hồi danh tính và đích lưu

Chọn hướng giữ nguyên subject ID theo J.3. [Fixture 13b48e7](../backend/tests/auth_restore.sql) chạy trực tiếp trong SQL Editor Supabase Zexen Singapore, postgres, pgcrypto 1.3. Với mỗi provider email và Google, tạo principal, identity và phiên giả. Chỉ mã hóa trường principal và identity đã chọn bằng PGP AES-256 trong bộ nhớ. Hoàn tác giao dịch con, kiểm nguồn đã mất rồi giải mã và nhập lại. Cả hai giữ user ID, identity ID, provider, provider ID và sub. Không có phiên Auth, refresh token, user ứng dụng hay phiên ứng dụng cho hai subject sau nhập.

SQL Editor trả `Success. No rows returned` sau rollback. Truy vấn độc lập lúc 12:58:36 UTC ghi 0 user và 0 identity có email thuộc miền thử, 0 phiên ứng dụng còn hiệu lực, upload và playback đều false. Không xuất dữ liệu ra laptop. Khóa ngẫu nhiên chỉ dùng trong giao dịch, không có khóa vận hành. Workflow backend hiện dùng bảng Auth giả tối thiểu và không chạy tệp này.

**Đã kiểm đích lưu Private bằng dữ liệu giả.** Kho riêng, nhánh `poc/kiem-tra-ban-ma`, commit `e54d723`, lượt `52309067985`, job `161774765300`. Chỉ chạy khi kho riêng tư, không checkout, không dùng secret dịch vụ. GitHub Pro trước khi push hiển thị compute 0,17/18 USD, storage 0/2 GB, phải trả 0 USD. Sau lượt chạy hiển thị 0,18/18 USD, 0/2 GB và 0 USD phải trả. Mức dùng chung có làm tròn, không quy toàn bộ chênh lệch cho một job.

- Runner Ubuntu 24.04 tạo 20.971.520 byte ngẫu nhiên. GPG AES-256 cho 20.971.599 byte. Chỉ gửi một tệp mã hóa, ZIP `18054044451` có 20.971.733 byte, cấu hình lưu 7 ngày. Digest ZIP trên trang kết quả khớp log upload.
- Tải đúng ID vào thư mục khác trong cùng job. So sánh từng byte bản mã rồi giải mã và so sánh đủ 20.971.520 byte gốc đều đạt. Đã chạy bước hủy khóa thử và dữ liệu gốc. Job thành công trong 8 giây, cả lượt 12 giây. Làm tròn 1 phút, dự toán 0,006 USD trong hạn mức theo đơn giá đã dùng ở Ngày 10.
- Một ZIP như mẫu giữ đủ 168 giờ tương ứng 3.523.251.144 byte-giờ. Nếu mỗi ngày có một bản cùng cỡ, 7 bản chiếm 146.802.131 byte, 30 bản dùng 105.697.534.320 byte-giờ. Cộng ba đợt ký Android thành 113.191.129.224 byte-giờ trước packet, Packages và các artifact khác. Tính theo kỳ, thay giả định dung lượng cũ cho kịch bản này, không cộng trùng. Bản thử tính riêng trong thời gian tồn tại.
- Đây là phép thử đường lưu với khóa tạm. Chưa đo kích thước DB mã hóa, chưa chứng minh giữ khóa vận hành tách riêng, giải mã ở phiên khác hay khôi phục Auth từ artifact. Không xuất DB hoặc video. Packet phải độc lập với bản DB.

Hết suất Free chặn thử liên dự án. Chưa chứng minh credential đăng nhập, Auth thật sau import hay ánh xạ cấp lại. Khi có đích test biệt lập phải chứng minh xuất/nhập qua kho riêng, đối chiếu binding, admission và FK trước khi mở. Nếu provider không hỗ trợ giữ ID, cần thử admin xác minh độc lập và mapping một-một, không nối theo email. Giữ maintenance và worker đóng trong phục hồi, không khôi phục phiên, challenge, lời mời hoặc quyền admin cũ. Thiếu quyết định hiện hành về xóa, thu hồi hoặc quyền tài sản thì tiếp tục đóng. Backup hằng ngày và diễn tập đầy đủ chờ Ngày 43/51–52.

### Quỹ giờ còn lại

Chủ dự án xác nhận chưa có số liệu. Giờ công thực lũy kế, giờ chờ riêng, dự phòng đã dùng và số dư thực của 36 giờ ban đầu đều **chưa biết**. Không lấy 27,5 giờ phân bổ, thời điểm commit hoặc phút runner làm giờ công. Trong phiên có mốc đọc dashboard và đối soát DB, chưa tách được giờ người thực hiện khỏi thời gian chờ. Cần ghi riêng công làm, theo dõi, sửa lỗi và chờ cho các phiên sau, cập nhật ở Ngày 30/44 hoặc khi vượt quỹ.

Ước lượng theo đầu ra còn thiếu so với §11.1. Cận thấp giả định tận dụng được PoC, cận cao tính thêm tích hợp và kiểm lại. Mỗi nhóm đã gồm kiểm thử tại chỗ. Không tính lại phần đã chạy hoặc cộng thêm thời lượng các ngày dự phòng.

| Gói | Tái dùng và việc còn lại | Giờ ước lượng |
|---|---|---:|
| P0–P1 | Đối chiếu băng thông bất thường khi có báo cáo cùng kỳ 1–2, Google thật và collision 1–3, kiểm phục hồi biệt lập 2–3 khi có đầu vào | 4–8 |
| P2 | Đã có migration 001–008, biên JSON, RPC và policy. Hoàn chỉnh catalog, grants, DTO và hợp đồng lỗi | 6–10 |
| P3 | Dùng lại guard, binding, export, proxy và validator. Phiên và cách ly tài khoản 5–7, upload bền vững, hủy và dọn 8–12, feed cơ bản, snapshot, player và tích hợp 10–15 | 23–34 |
| P4 | Social và comment 11–16, profile, avatar, quản lý video và search 12–17, worker và cá nhân hóa từ Embed 9–13, admin, xóa và vận hành định kỳ 7–11 | 39–57 |
| P5 | Bảo mật, tranh chấp, kiểm thử xuyên tầng, thiết bị, accessibility, hiệu năng, CI, hạn mức và sửa lỗi nghiệm thu | 22–34 |
| P6 | Quyền nội dung, seed, notice, tester, runbook, diễn tập phục hồi và bàn giao | 10–16 |
| Tổng | 104–159 giờ tác nghiệp + 26–39,75 giờ dự phòng mới tính theo 25% | **130–198,75** |

Nếu khép được mốc này, Ngày 12–60 còn 49 ngày. Tính cả việc tồn ở trên vào nhu cầu quỹ này, không cộng ngày để xử lý tồn. Phân bổ cũ còn 46 × 2,5 = 115 giờ tác nghiệp. Tới trần 147 giờ chỉ còn tối đa 32 giờ trống theo lịch, gồm 9 giờ ở Ngày 55/57/59 và 23 giờ rải trên 46 ngày. Số này không chứng minh còn đủ dự phòng thực tế.

| Nhu cầu gồm dự phòng | 2 giờ/ngày · 98 giờ | 2,5 giờ/ngày · 122,5 giờ | 3 giờ/ngày · 147 giờ |
|---|---:|---:|---:|
| Thấp 130 giờ | Thiếu 32 | Thiếu 7,5 | Dư 17 |
| Trung điểm 164,375 giờ | Thiếu 66,375 | Thiếu 41,875 | Thiếu 17,375 |
| Cao 198,75 giờ | Thiếu 100,75 | Thiếu 76,25 | Thiếu 51,75 |

**Chủ dự án giữ 60 ngày là mục tiêu có điều kiện.** Với 49 ngày cần bình quân ít nhất 2,66 giờ/ngày ở đầu thấp, 3,36 giờ ở trung điểm hoặc 4,06 giờ ở đầu cao khi làm tròn lên đến 0,01 giờ. Nếu giữ trần 3 giờ, phương án trung điểm cần thêm 6 ngày công, đầu cao thêm 18 ngày. Chưa duyệt kéo dài lịch, cắt MUST hay lấy ngày social/search bù cho feed. Giờ vận hành sau mở thử tính riêng bằng 3 tuần × lượt kiểm mỗi tuần × thời gian thực đo mỗi lượt, cộng sự cố và yêu cầu dữ liệu.

**Bàn giao có điều kiện cho Ngày 12–30.** Chủ dự án tạm hoãn Google và chưa chốt giờ/ngày. Lúc 20:57, ADB xác nhận Pixel_4 đang chạy bản 1.0 (2), min 26, target 35, SHA-256 của base.apk khớp [APK ký 87a2318](#apk-sau-khi-sửa-webm). Không mở đăng nhập hoặc sửa giao diện.

Khi có tài khoản thử được phép, kiểm đăng nhập và collision Google. Đã đo hai upload cùng API/lexical trên runner. Đối chiếu lại băng thông toàn tài khoản khi có báo cáo bao gồm ngày 28/12, tiếp tục đóng tải và phát. Giữ G09 chờ khi chưa có đích phục hồi độc lập. Không yêu cầu diễn tập đầy đủ hoặc chạy feed trước lịch để khép bước đánh giá PoC. Chưa mở tester, chưa chuyển ngày.

## Ngày công 12 · Catalog DB và hợp đồng API

Chủ dự án cho phép tiếp tục có điều kiện từ `kiem-chung/danh-gia-poc` sạch tại `907c8a3`. Được push nhánh `feat/catalog-db-api` và chạy Backend trên GitHub Actions. Không merge, deploy, chạy migration vào Supabase hay gọi dịch vụ media. Giữ hai quyền tải/phát và `reconciled` ở false theo lần đối soát trước. Không mở tester, không seed. Chưa xác minh lại số đo Cloudinary, chưa có môi trường Supabase Free độc lập, chưa thử Google thật. Không suy ra G01–G05, G06 hoặc G09 đã đạt. Mục tiêu 60 ngày vẫn có điều kiện, chưa có giờ công cũ hoặc quỹ giờ/ngày đã chốt.

### Đối chiếu schema và quyền

Dùng §6.3, §7.3, B, J và C03–C13. DDL chuẩn ở [migrations](../backend/migrations). [Truy vấn catalog](../backend/tests/catalog.sql) xuất danh sách cột theo thứ tự, kiểu, dấu `?` cho nullable, default sau `=`, định nghĩa CHECK/PK/UNIQUE/FK, index, trigger, ACL, function và quyền mặc định vào log CI của cả hai DB. UUID cho khóa công khai, thời gian UTC, counter mặc định 0 có CHECK không âm. Không có notifications, ANN hay schema ứng dụng thứ hai.

| Nhóm bảng | DDL và bất biến |
|---|---|
| users, user_profiles | [002](../backend/migrations/002_auth.sql) giữ notice và thời điểm chấp nhận, avatar URL và public ID cùng null hoặc cùng có, avatar_version và input_version không âm. Profile có vector(768) nullable, contract, source_version, dirty. Username có unique lower và hai index trigram cho tìm người. |
| auth_invitations, app_auth_bindings, app_sessions, app_auth_challenges | 002 và [005](../backend/migrations/005_google.sql). Invitation chỉ giữ hash. Hai FK vòng SET NULL. Một binding có provenance, unique provider/subject và khóa ba cột cho session. Hạn 168 giờ không trượt. Nonce hash 10 phút, bằng chứng tạo session Google do trigger Auth ghi. |
| operational_usage_daily | [006](../backend/migrations/006_usage.sql). Khóa provider/ngày UTC, delta byte/lần gọi tách snapshot và measured_at. policy_version, policy_reviewed_at, upload_allowed, playback_allowed cùng null hoặc cùng có. Review không suy ra từ ngày mới. |
| videos, upload_requests | [007](../backend/migrations/007_upload.sql), [008](../backend/migrations/008_publish.sql), [009](../backend/migrations/009_catalog.sql). Giữ caption NFC và hashtags đúng thứ tự ở video liên kết. Request giữ kind, metadata_hash, primary/thumbnail bytes và SHA-256, token, lease và mảng từng attempt. AVATAR giữ expected_avatar_version và video_id null. Hai FK composite NO ACTION ban đầu trì hoãn. FK bổ sung từ videos.id sang upload_requests.video_id dùng unique đã có, chặn ghép AVATAR dù FK ngược bỏ qua null. Tạo hoặc purge cặp trong một transaction. |
| cleanup_jobs, deletion_markers, admin_audit_log | 007 và 009. ASSET và AUTH_USER có khóa riêng, không phụ thuộc cascade user. Job có FK deletion_operation_id nullable NO ACTION. Marker duy nhất mỗi subject, inventory gồm target_key, job_id, request_id, attempt_token, settle_after, ba trường cuối có thể null. Không ghi COMPLETED trước khi đóng inventory. Audit giữ ID, action, target, thời điểm và mã kết quả đã lọc. Kiểm từng job DONE và kết quả đến muộn thuộc RPC xóa sau này. |
| likes, favorites, follows, comments, blocks, reports | 009. PK cặp và cascade hai đầu, cấm tự theo dõi/chặn. Comment phẳng 1–500, index theo video và thời gian/ID giảm dần. Report đúng một đích, reason và status theo allowlist. Favorites, blocks, reports chỉ có schema, không cấp đường ghi hay API/UI. |
| watch_events, daily_video_views | Chỉ một DDL ở 009 theo §6.3. BIGSERIAL nội bộ, unique user/event, kiểm watch từ 3.000 ms, skip dưới 3.000 ms và trần duration, share có duration null nhưng API chưa nhận. Ledger riêng PK user/video/ngày UTC, giữ view khi purge raw. |
| feed_sessions | 009. Unique user/creation, mode, replay, page_size 1–20, items mảng tối đa 200, cold_start và initial_empty_reason NO_CONTENT hoặc ALL_SEEN chỉ khi ban đầu rỗng. TTL 30 phút, index expiry. Chọn giữ nguyên items trong thời gian giữ tombstone 24 giờ. EXHAUSTED chỉ là lý do phản hồi. |

**Nguồn bộ đếm.** Trigger sau insert/delete thực trên likes, favorites, comments, daily_video_views và follows. Khóa hai đầu follow theo UUID tăng. Trigger video tính chênh lệch khi vào/ra PUBLISHED, bỏ phép tăng thủ công khỏi complete_upload cùng transaction migration. Giữ trigger BEFORE ghi search_vector cấu hình simple, index GIN cho vector tìm text và hashtags, index thời gian theo chủ/PUBLISHED, index pending và lease cho cleanup. Không UPDATE khóa quan hệ để chuyển chủ. Reconcile sau này khóa parent trước COUNT ở READ COMMITTED, mỗi batch tối đa 100.

**Quyền.** Chạy bằng postgres là role tạo object, dùng extensions cho vector và pg_trgm. [001](../backend/migrations/001_runtime_policy.sql) thu hồi EXECUTE công khai. Từ 002 thu hồi mặc định EXECUTE toàn cục của PUBLIC và quyền theo schema public cho đúng current_user trên table, sequence và function. RLS không policy client trên 21 bảng. [Ma trận quyền](../backend/tests/grants.sql) kiểm sau từng migration, gồm owner, quyền kế thừa, quyền cột và chữ ký chính xác. [Probe](../backend/tests/auth.sql) tạo mới bảng, sequence và hàm rồi rollback. service_role BYPASSRLS chỉ đọc sáu bảng auth và ghi cột được cấp theo 002 cho RPC invoker, không có quyền trực tiếp trên 15 bảng còn lại hoặc sequence. Chưa cấp USAGE sequence khi chưa có đường ingest. Các hàm trigger, kiểm JSON và settle_upload chỉ dùng nội bộ. SECURITY DEFINER của Google cần đối chiếu auth, của quota/media cần thao tác bảng riêng. Owner postgres, search_path rỗng, tên quan hệ có schema. Không cấp trực tiếp cho anon/authenticated.

### Catalog giao dịch và lịch RPC

Một lần gọi RPC là một transaction. Auth, Cloudinary và đọc lại sau commit ở ngoài transaction. Retry deadlock/serialization tối đa hai lần cùng ý định, không gọi lại provider trong vòng retry. Backend xác minh JWT và binding, không nhận actor từ payload. RPC nghiệp vụ khóa và kiểm lại user ACTIVE, admitted, không ban, session cùng subject/provider còn hạn và chưa revoke, quyền owner/admin và visibility tại thời điểm thao tác. RPC tạo phiên, operator và worker có đầu vào riêng như bảng dưới. Thứ tự khóa khi cần là advisory tăng dần → users UUID tăng → session/binding của user → user_profiles → videos UUID tăng → relation/ledger/job. Usage sau users và trước request, lấy trước video nếu cần cả hai. Không lấy khóa service sau row lock.

| Phạm vi | Đã có và đơn vị atomic | Lịch phần còn lại |
|---|---|---|
| Admission và phiên | [003](../backend/migrations/003_auth_rpc.sql), [004](../backend/migrations/004_session_user.sql), 005. claim_invitation cấp lease riêng. create_auth_challenge và consume_auth_challenge tách trước exchange. prepare_google kiểm collision, finish_google kiểm bằng chứng authoritative. admit_user ghi user, profile, consume, binding và gọi open_app_session cùng commit. session_user_info chỉ đọc. | 13 kiểm refresh và revoke dưới khóa, thay binding phải revoke, audit, xóa session tham chiếu rồi đổi binding. Không đồng ý notice qua refresh. 14–15 nối Android. |
| Policy và ngân sách | record_usage_review lấy (90101,4), ghi snapshot, DB time, UUID và cờ. get_runtime_policy đọc review mới nhất xuyên UTC, thiếu hoặc quá 24 giờ đóng. Không route review cho client. | 16 đối soát delta, reservation chưa phản ánh và tranh chấp, 44 kiểm mở lại khi đủ điều kiện. |
| VIDEO và AVATAR | upload_access kiểm user/session/notice/policy. reserve_upload VIDEO lấy (90101,1) trước user, usage, request, ghi cặp, ID tài sản và lease trước provider. complete_upload gọi settle_upload nội bộ kiểm token, lease, actor và media, ghi usage và publish. fail_upload chỉ ghi lỗi, usage, dọn đúng attempt. get_upload_status chỉ owner. | 16–17 hoàn thiện reserve/reclaim hai kind, watermark, release và replay. 18 claim_cleanup lấy (90101,2), finish_cleanup fence token/lease. 19 set_video_visibility, delete_video kiểm hai hold và DELETED terminal, enqueue trước purge. 36 complete_avatar kiểm expected_avatar_version dưới khóa, swap, tăng version và enqueue ảnh cũ một lần. |
| Vector, feed và profile | Chỉ có DDL, trigger tìm kiếm và thư viện lexical. | 21 claim embedding (90101,3), complete/retry theo lease và token. 22–23 đọc eligibility/policy, create_feed_session khóa user tra creation trước eviction, tối đa hai phiên active. 27–28 compute_user_profile khóa user/profile, CAS source_version và xếp hạng. |
| Events, quan hệ, bình luận | Trigger giữ bộ đếm, chưa có RPC nghiệp vụ. | 25 ingest_events ghi raw mới rồi ledger khi đủ điều kiện, không tính self, ACK sau commit. 31 set_like, 32 set_follow, 33 create_comment và delete_comment khóa parent trước relation. 35 đọc/sửa profile, 38 search-v1, 40 đối soát. |
| Admin và xóa | Chỉ có schema. | 41 hide/ban đọc role DB, revoke, invalidate, audit. 42 begin_account_delete kiểm admin đăng nhập mới ≤5 phút, DELETING, revoke, fence, chụp cả intent pending, gắn job cũ/mới vào operation trước cascade. Đọc trạng thái từ inventory, FAILED nằm trong remaining, chỉ COMPLETED khi mọi đích DONE và không còn attempt chưa đối soát. 43 maintenance và purge giữ DONE khi operation mở, marker đến hết hạn backup còn khôi phục +30 ngày. |

### Hợp đồng HTTP bàn giao

Base của bản demo đã ghi nhận là `https://zexen.onrender.com/api/v1`. Các đường dẫn dưới đây tính từ base, chưa triển khai nhánh này lên host. “PoC” nghĩa là đã gắn handler trong [mux Go](../backend/cmd/api/main.go). Số ngày là lịch hiện thực nghiệp vụ. [DTO auth](../backend/internal/modules/auth/dto.go), [video](../backend/internal/modules/videos/dto.go), [user](../backend/internal/modules/users/dto.go), [feed và event](../backend/internal/modules/feed/dto.go), [social](../backend/internal/modules/social/dto.go), [search](../backend/internal/modules/search/dto.go), [admin](../backend/internal/modules/admin/dto.go) quy định tên JSON và nullable. ID là UUID, thời gian UTC ISO 8601. Trường con trỏ response trả null trừ khi ghi rõ có thể vắng. UserSummary chỉ có id, username, display_name, avatar_url nullable. Mọi URL do server trả. Không dựng URL hoặc suy diễn trạng thái từ mã HTTP.

| Method và đường dẫn | Đầu vào → thành công, trường hợp cần phân biệt | Lịch |
|---|---|---|
| GET /health, GET /ready | 200 ok cho process. Ready tối đa 3 giây, 200 ready kèm runtime_policy gồm version, upload_allowed, playback_allowed, lease_ttl_seconds=60 kể cả khi đóng. Lỗi dependency 503. Không suy quota từ health. | PoC |
| POST /auth/register, POST /auth/login | [Email](../backend/internal/modules/auth/email.go) và mật khẩu. Đăng ký thêm username, display_name, invitation_code, notice_version → 201. Login cho phép notice_version → 200. User, session, email_ownership_verified=false. 401 INVALID_CREDENTIALS, 403 REGISTRATION_NOT_AVAILABLE, 409 USERNAME_UNAVAILABLE. | PoC, 13 |
| POST /auth/challenge, POST /auth/google | 200 challenge_id, nonce, expires_in=600. [Google](../backend/internal/modules/auth/google.go) nhận challenge_id, nonce, id_token, notice_version tùy chọn khi đăng nhập. Admission thêm invitation_code, username và bắt buộc notice_version. 200/201 user và session. 401 INVALID_TOKEN hoặc 403 ACCESS_NOT_AVAILABLE. | PoC, 13–15 |
| POST /auth/refresh, POST /auth/logout | Refresh nhận session_id và refresh_token, trả 200 user và session đã xoay cùng hạn ứng dụng, mismatch 401 SESSION_INVALID. Logout Bearer, không body, 204 hoặc 503 AUTH_REVOCATION_PENDING khi đã revoke ở DB, details.app_session_revoked=true. Không retry POST mù. | 13 |
| GET /feed, GET /feed/popular | hybrid hoặc popular. Trang đầu creation_id, limit, replay tùy chọn. Trang tiếp cursor và cùng limit. 200 videos, next_cursor nullable, has_more, feed_mode, cold_start, empty_reason nullable. Có video thì empty_reason=null, mỗi item có recommendation_reason personalized/popular/exploration. Ngoài feed có thể bỏ recommendation_reason. 400 INVALID_FEED_REQUEST, 409 FEED_CREATION_CONFLICT, 410 FEED_SESSION_EXPIRED. | 22–23, 28 |
| POST /videos/upload | Multipart caption, hashtags trước video và thumbnail. 201 công bố, 200 replay, 202 chờ kèm Retry-After. Bọc video gồm id, upload_request_id, status, embedding_status. | PoC, 16–17 |
| GET /uploads/{upload_request_id} | 200 [status owner](../backend/internal/modules/videos/status.go), không có hoặc khác chủ 404. resource.kind VIDEO có id=video_id. Với AVATAR, id là chủ, video_id, status, embedding_status null, avatar_url chỉ xuất hiện nếu đúng request thành công còn gắn. state RESERVED/UPLOADING/PROCESSING/SUCCEEDED/FAILED/CANCELLED, error_code nullable và cleanup_pending riêng. | PoC, 17/36 |
| GET /videos/{id}, GET /users/{id}/videos | 200 video hoặc list. Công khai trả Video khả kiến có URL, thumbnail và duration. Owner/admin có Management với ba trường này nullable trước xác minh, upload_request_id, hai hold, status, embedding_status PENDING/READY/FAILED và error_code nullable. Filter status chỉ quản lý, mặc định UPLOADING/PROCESSING/PUBLISHED/HIDDEN/FAILED. DELETED không liệt kê, detail 404. | 19/35 |
| PATCH /videos/{id}/visibility, DELETE /videos/{id} | Owner gửi hidden → 200 video_id, status, owner_hidden, moderation_hidden. 409 VIDEO_NOT_READY/VIDEO_DELETED. Xóa bởi owner/admin → 202 video_id, DELETED, cleanup_pending=true hoặc 204 nếu đã dọn/không còn. | 19 |
| POST /events | 1–20 event_id, video_id, event_type watch/skip, watch_duration_ms nguyên. 200 sau commit gồm accepted, duplicates, rejected[{event_id,code}], counted_views. VIDEO_UNAVAILABLE, INVALID_DURATION và EVENT_ID_CONFLICT riêng từng item. Lỗi cấu trúc cả batch 422, DB rollback 503. | 25 |
| PUT hoặc DELETE /videos/{id}/like, PUT hoặc DELETE /users/{id}/follow | Không body. 200 liked và like_count hoặc following và follower_count. Khi bỏ quan hệ với đích không còn xem được trả false và count=null. Tự follow 422 SELF_FOLLOW_NOT_ALLOWED. | 31–32 |
| GET hoặc POST /videos/{id}/comments, DELETE /comments/{id} | 200 list Comment, 201 comment và comment_count khi tạo với content 1–500. Chỉ tác giả/admin xóa, 204 cả khi đã xóa. Mất ACK tạo thì đọc lại danh sách. | 33–34 |
| GET /users/{id}, PATCH /users/me | me theo actor. 200 user, bio nullable, follower_count, following_count, video_count, is_following. PATCH ít nhất một trường, display_name 1–50 không null, bio ≤160 bỏ qua thì giữ, null hoặc rỗng thì xóa. | 35 |
| POST /users/me/avatar | Một part avatar JPEG/PNG tối đa 2048×2048. 201 hoặc 200 replay có upload_request_id, avatar_url và avatar_version. 202 có upload_request_id, state và Retry-After. | 36 |
| GET /search | q NFC trim 1–100, type video hoặc user, limit/cursor. 200 type và list Video hoặc UserSummary. Hashtag bắt đầu # trên nhánh video phải đúng một tag, sai 422. | 38 |
| PUT /admin/videos/{id}/hide, PUT /admin/users/{id}/ban | hidden hoặc banned và reason 1–200. 200 Visibility hoặc user_id, banned. Không gỡ hold owner. 409 VIDEO_DELETED/MEDIA_UNAVAILABLE. | 41 |
| POST /admin/users/{id}/deletion, GET /admin/deletions/{operation_id} | confirm=DELETE, verified_request_ref 1–120 đã lọc → 202 operation_id và state. 403 REAUTHENTICATION_REQUIRED khi login quá 5 phút. Đọc 200 ACCEPTED/CLEANUP_PENDING/FAILED/COMPLETED với requested_at, completed_at nullable, remaining_jobs, failed_jobs và last_error_code nullable. | 42 |
| GET và POST /admin/maintenance | GET limit tùy chọn → 200 cleanup, embedding, failed_jobs, quota, checked_at. POST kind cleanup/embedding/reconcile/purge và limit 1–100, hai loại đầu tối đa 20 hoặc retry_job_id thay limit. 200 processed, pending, failed. | 43 |

**Biên chung.** Bearer + session hợp lệ cho nghiệp vụ. Sai quyền xem hoặc quản lý 404, actor bị chặn 403, thiếu admin 403 ADMIN_REQUIRED. Fresh login sai notice và upload chưa chấp nhận trả 403 NOTICE_ACCEPTANCE_REQUIRED với details.current_notice_version. Không thêm part notice. Dữ liệu cá nhân private, no-store. [Envelope](../backend/internal/lib/apperror/error.go) có error.code, message, request_id, retryable và details nếu cần. 429 kèm Retry-After. Hai lỗi ngân sách 503 UPLOAD_BUDGET_PAUSED/DEMO_BUDGET_PAUSED không tự retry. 503 STORAGE_UNAVAILABLE và 504 UPLOAD_TIMEOUT không có nghĩa hết quota.

- [Input](../backend/internal/middleware/input.go) kiểm header logic 16.384 byte (431), JSON 65.536 (413), raw query 4.096 (414), cursor đã decode 2.048 và depth 8 (422). JSON sai cú pháp hoặc dư token 400, sai tên/kiểu, khóa trùng, Unicode lỗi, query lạ/lặp 422. Deadline header và đọc JSON riêng 10 giây, body timeout 408 nếu còn ghi được. Parser có thể không trả JSON.
- [Multipart](../backend/internal/modules/videos/multipart.go) dùng Idempotency-Key và đúng một X-{Video,Thumbnail,Avatar}-Bytes cùng X-{Video,Thumbnail,Avatar}-SHA256 cho từng file tương ứng. Số thập phân dương canonical, hash hex thường 64 ký tự. Video 52.428.800, thumbnail 524.288, avatar 5.242.880 byte, tổng 53.026.816 hoặc 5.308.416. Metadata mỗi field ≤4.096 byte, caption 1–300, tối đa 10 tag 1–30 chữ/số Unicode hoặc _. Sai khai báo 422 VALIDATION_ERROR, sai cấu trúc 400 INVALID_MULTIPART, sai định dạng 400 INVALID_FILE, quá file 413 FILE_TOO_LARGE, hash/cỡ thực lệch 422 INVALID_FILE, khác fingerprint 409 IDEMPOTENCY_CONFLICT, terminal 409 STALE_UPLOAD. upload-fingerprint-v1 dùng LP UTF-8 U32BE và cỡ U64BE, avatar để caption/tag/thumbnail trống. Chờ kiểm stream avatar khi có handler.
- [Phân trang](../backend/internal/middleware/page.go) trả mảng rỗng thay null, next_cursor null ở cuối, has_more boolean. Limit mặc định 10, miền 1–20. Ký HMAC với hai khóa tách biệt cho owner_tag và payload, không lưu khóa vận hành trong repo. Gắn route gồm ID, filter, limit. Cursor lỗi 400 INVALID_CURSOR, feed khác chủ 404. List thời gian dùng created_at,id giảm dần. Feed ký session, offset đã quét, mode, replay, hạn. Khi nối DB cần kiểm offset ≤ độ dài thật, recheck visibility và trạng thái thu hồi. search-v1 ký q, type, cutoff snapshot_time của transaction DB và tuple rank,created_at,id giảm dần. Cutoff không đóng băng visibility hoặc commit muộn. Nhánh hashtag rank 1.000.000, FTS simple dùng floor(10⁶ × ts_rank_cd với normalization 32), người dùng lấy floor(10⁶ × similarity lớn nhất) từ 300.000. SQL search theo lịch 38.
- [Hạn mức](../backend/internal/middleware/limit.go) dùng cửa sổ (now−T,now] và bucket burst N tốc độ N/T, tối đa 4.096 khóa. Login và Google 5/15 phút, challenge 10/15 phút, register 3/giờ, refresh 10/phút theo session và IP. Khóa IP theo peer, xác minh proxy vẫn chờ. VIDEO và AVATAR riêng 5 ý định/giờ mỗi user. [010](../backend/migrations/010_upload_window.sql) sửa RPC VIDEO hiện có để đếm reserved_at, không dời mốc khi retry. Cùng phút, like/follow chung 30, tạo comment 10, feed 30, search 20, mặc định 100, events 60 request và 120 item cùng reserve. RAM mất khi restart, DB giữ reservation. Khi gắn các handler list sau này cần áp ReadPage theo pattern thay kiểm query rỗng của mux hiện tại. Chưa cấp route hoặc quyền mới cho client.

### Bằng chứng trên cloud và bàn giao

**Đạt phạm vi Ngày 12 trên môi trường test biệt lập. G06 còn chờ các RPC và kiểm chứng xuyên tầng.** Ngày 28/12/2026, [Backend](../.github/workflows/backend.yml) trên ubuntu-24.04 chạy PostgreSQL 16, pgvector 0.8.2, PostgREST 18.0 kiểm SHA-256. [Job cuối 161853882706](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52332201640/job/161853882706) ở `29376c8` đạt sau 150 giây. Go 1.24.13 linux/amd64, verify module, lint 0 lỗi, vet, 37 test Go cấp cao nhất với race, build native và smoke health 200, ready 503 khi thiếu cấu hình DB. Ready có policy, JWT, Auth, Cloudinary và lỗi vận chuyển kiểm bằng fixture trong test Go, không gọi dịch vụ thật.

- [Hai DB](../backend/tests/schema.sh) độc lập trên runner. Fresh chạy 001–010. Upgrade chạy 001–008, [ghi dữ liệu giả](../backend/tests/poc.sql) vào cả 10 bảng rồi chạy 009, [kiểm lại từng dòng](../backend/tests/upgrade.sql) trước 010 chỉ thay function. Giữ binding, phiên đã revoke, video đã công bố, request, job và policy đóng. Mỗi DB có 21 bảng, 154 constraint, 52 index, 8 trigger ngoài trigger hệ thống, một sequence, 23 function gồm 15 RPC cấp EXECUTE cho service_role. Một định nghĩa watch_events. Kiểm catalog, auth, google, usage, upload, lexical đạt trên cả hai.
- Ép kiểm FK deferred bằng SET CONSTRAINTS ALL IMMEDIATE. Từ chối sai owner, sai video và video nối vào avatar. Cặp hợp lệ ghi và cascade được. Thử nhân đôi quan hệ, purge raw vẫn còn view, cascade user vẫn giữ marker, job, audit. Thử retry giữ nguyên mốc, chặn ý định VIDEO thứ sáu, nhận lại khi một mốc đã ra khỏi cửa sổ. Không dùng các ca này để kết luận đã kiểm đồng thời mọi mutation.
- [PostgREST](../backend/tests/permissions.py) chạy thật trên runner, khóa ký tạm trong bộ nhớ, Auth dùng bảng giả. Mỗi DB có 25 phép thử cho từng nhóm không token, JWT anon tương đương quyền public và JWT authenticated. GET cả 21 bảng, PATCH role và view_count, gọi RPC đọc policy và tạo challenge. Tổng 150/150 từ chối với SQLSTATE 42501, HTTP lần lượt 401/401/403, kiểm lại không đổi role/counter hay tạo challenge. Đối chứng service_role đọc được policy đóng. GraphQL không bật trên runner. Chưa thử gateway publishable key của Supabase thật trên 21 bảng, không suy từ kiểm tra 6 bảng cũ. Kiểm lại Data API và GraphQL nếu bật khi có môi trường được phép.
- [Lượt đầu](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52330318328) 117 giây dừng do Auth giả thiếu encrypted_password. [Sau sửa](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52330852330) 153 giây đạt. [Lượt DTO](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52331554226) 32 giây dừng do lint selector thừa. [Lượt sau](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52331766539) 88 giây bắt được probe 401 còn kỳ vọng no-store cũ. Đã giữ private, no-store cho lỗi upload/status và sửa test tương ứng. Lượt cuối kiểm cả quyền theo cột và signature, bộ đếm khi công bố video, hạn mức, [cursor](../backend/internal/middleware/page_test.go) và [DTO](../backend/internal/modules/users/dto_test.go).
- GitHub Pro trước chạy hiển thị gói 0 USD/tháng, compute dùng 0,20/18 USD, storage 0/2 GB có thể làm tròn, Actions 1,60 USD được bù đủ, phải trả 0 USD. Năm job 540 giây, làm tròn riêng 2 + 3 + 1 + 2 + 3 = 11 phút Linux chuẩn trên repo public, 0 byte-giờ artifact, dự kiến 0 USD phải trả. Không đọc lại được Billing cuối phiên vì trình duyệt mất kết nối. Không dùng phút CI làm giờ công.

**Bàn giao.** Ngày 13 có thể dùng schema, DTO và fixtures này cho phần session độc lập. Giữ kiểm chứng Google thật và proxy IP ở trạng thái chờ. Không tạo khóa cursor vận hành trước khi có đường dùng. Khi tích hợp 13–44, kiểm các khóa rate của từng handler, nhất là Google hiện kiểm IP trước khi có subject đã xác minh, rồi mới kiểm subject. Không coi đây là bằng chứng đã xử lý mọi race. Ngày 45/58 chạy lại cùng hai DB, bổ sung matrix A/B/admin/anonymous, concurrency, quyền và lỗi từng endpoint trên candidate. Không thay đổi UI hoặc APK, chưa bắt đầu Ngày 13.

## Ngày công 13 · Phiên ứng dụng, refresh và logout backend

Ngày 28/12/2026, xuất phát từ `feat/catalog-db-api` sạch tại `53e0c50`, khớp GitHub. Chủ dự án duyệt nhánh `feat/auth-session`, CI miễn phí và một tài khoản email tổng hợp qua kho Private. **Đạt T01 phần server trong phạm vi Ngày 13** với bằng chứng dưới đây. Google thật được hoãn theo quyết định của chủ dự án. G03 và G06 vẫn chờ. Không merge, deploy hoặc áp migration 009–011 lên Supabase thật.

### Hợp đồng bàn giao cho Ngày 14–15

Đối chiếu C02–C04, §2.3.1, §7.3–7.4, §8.2.1/3/5, §10, A, B, F.1 và L.1. [Mux](../backend/cmd/api/main.go), [DTO](../backend/internal/modules/auth/dto.go), [handler phiên](../backend/internal/modules/auth/session.go) dùng base `/api/v1`. Auth trả no-store. Giữ các quy tắc JSON, query, header, deadline và envelope đã ghi ở [Ngày 12](#hợp-đồng-http-bàn-giao).

| POST | Kết quả và cách xử lý |
|---|---|
| /auth/login, /auth/google | Giữ response đăng nhập hiện có. Kiểm JWT, Admin identities và binding, không lấy provider từ client hay user_metadata. 403 ACCESS_NOT_AVAILABLE nếu có collision hoặc không đủ bằng chứng. Notice phiên bản theo provider vẫn là poc-email-v1 và poc-google-v1. Khi cần chấp nhận lại, 403 NOTICE_ACCEPTANCE_REQUIRED có details.current_notice_version. Chỉ fresh login sau khi đọc và xác nhận đúng nội dung mới ghi acceptance. |
| /auth/refresh | JSON bắt buộc đúng hai trường session_id (UUID chữ thường) và refresh_token (chuỗi không trắng). 200 trả user và session gồm access_token, refresh_token, session_id, expires_in thực từ Auth và app_expires_at UTC giữ nguyên. 401 SESSION_INVALID khi phiên hoặc bằng chứng không khớp. 503 SERVICE_UNAVAILABLE khi DB, JWKS, mạng hoặc provider tạm lỗi. Không suy ra đã revoke hay token chưa xoay. Refresh giữ nguyên notice, upload vẫn chặn nếu notice cũ. |
| /auth/logout | Không body, một Bearer JWT. 401 INVALID_TOKEN nếu JWT không hợp lệ, 401 SESSION_INVALID nếu không có row thuộc actor. DB chưa xác nhận trả 503 SERVICE_UNAVAILABLE khi lỗi, không gọi sign-out. Sau khi DB xác nhận revoke, chỉ trả 204 khi Auth xác nhận scope local. Nếu chưa xác nhận từ Auth, 503 AUTH_REVOCATION_PENDING, error.details.app_session_revoked=true, retryable=false. Logout lặp giữ mốc revoke cũ, có thể gọi lại đúng scope. |

- App không tự retry POST auth. Refresh single-flight, chỉ thay cặp token cùng owner/generation. Không chia kết quả theo ID do client khai báo. [Supabase có ngoại lệ reuse](https://supabase.com/docs/guides/auth/sessions), kể cả khi mất phản hồi. Handler tuần tự hóa từng session trong tiến trình, mỗi request tự chứng minh token. Không giữ transaction DB khi chờ Auth. Logout xóa credential, cache và hủy công việc local cả khi offline hoặc có lỗi. Offline không xác nhận thu hồi server. Không dùng refresh để mở lại phiên đã thu hồi. Xử lý Android thuộc lịch sau.
- [Rate](../backend/internal/middleware/limit.go) dùng IP kết nối trực tiếp. Chưa xác minh danh sách proxy Render nên bỏ qua X-Forwarded-For, có thể giới hạn chung nhiều người sau proxy. Email login và Google chung IP 5/15 phút, thêm hash email chuẩn hóa hoặc Google sub đã verify. Giữ chỗ IP khi xác minh chữ ký, reserve đồng thời trước consume challenge. Lỗi khi chưa có subject tính IP. Register 3/giờ theo IP và hash lời mời, challenge 10/15 phút theo IP, refresh 10/phút theo IP và session. Các route này không bị trừ thêm lượt default khi trả 429. Logout theo IP mặc định 100/phút. 429 RATE_LIMITED có Retry-After giây. Bộ đếm RAM mất khi restart.

### Giao dịch và quyền

[Migration 011](../backend/migrations/011_sessions.sql) giữ nguyên 21 bảng và ACL cột. Hai helper nội bộ matches_identity và lock_app_session không cấp EXECUTE cho service_role. Revoke dùng invoker. Mở phiên, kiểm refresh và đổi binding dùng definer để đọc Auth hoặc thực hiện thao tác vượt quyền cột, owner postgres, search_path rỗng. Chỉ service_role gọi RPC ngoài. Một RPC một transaction. [Adapter](../backend/internal/lib/supabase/auth.go) retry tối đa hai lần chỉ khi RPC báo 40P01 hoặc 40001. Bỏ retry lồng nhau ở upload. Không lặp exchange hay thao tác ngoài DB theo retry này.

- open_app_session xác minh lại đúng một identity Auth, session, binding và trạng thái actor. EMAIL so identity ID, GOOGLE so provider ID và chặn credential mật khẩu ngoài binding. TTL 168 giờ từ đồng hồ DB. refresh_app_session kiểm dưới khóa trước và sau exchange. Go xác minh riêng chữ ký ES256/RS256, issuer, audience, role, exp, nbf nếu có, sub và session_id rồi đọc Admin API. So hai lần đọc về owner, provider, subject, provenance, approved_at, created_at và expires_at. Không có đường tạo phiên hoặc cập nhật acceptance trong refresh.
- Guard đọc session_user_info mỗi request. upload_access kiểm lại user rồi session và binding dưới khóa trước nghiệp vụ. revoke_app_session chỉ nhận cặp ID từ JWT, không phụ thuộc phiên còn được phép dùng API nghiệp vụ. Phiên bị chặn từ commit revoke dù JWT còn hạn.
- review_auth_binding là RPC hỗ trợ quản trị, không có endpoint liên kết. Operator phải xác minh độc lập người được mời và subject qua kênh gốc, lấy identity_id và updated_at qua Auth Admin ngoài transaction cùng approved_at của binding. Không dùng trùng email làm bằng chứng. RPC kiểm phiên và role admin riêng với đích, khóa người dùng theo UUID tăng, kiểm lại phiên bản và identity, revoke, ghi audit tối thiểu, DELETE tất cả phiên đích trước UPDATE binding thành ADMIN_REVIEW. Phiên Auth cũ hơn mốc duyệt không được mở lại. Fixture kiểm đầu vào của operator, không chứng minh đã thực hiện xác minh một người thật.

### Bằng chứng và phạm vi kiểm thử

- [CI DB bfc1396](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52335146959) đạt. [CI e24f6eb](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52336917448) dừng ở staticcheck QF1003 và SA4000 trong test. Đổi sang switch và đọc đủ hai kết quả goroutine trước khi so. [CI effd28d](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52337172805) đạt 43 test Go cấp cao nhất. Sau đó sửa giới hạn retry ở upload, nhận diện rollback 40001 khi đăng ký và thêm hồi quy nhiều IP.
- [CI cuối d0db357](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52337879299/job/161873301902) đạt trên ubuntu-24.04 với Go 1.24.13, go mod verify, lint 0 lỗi, go vet, 45 test Go cấp cao nhất với race, build native và smoke health 200, ready 503 khi thiếu DB. Health đầu 8.501 µs. Không build hoặc chạy test trên laptop.
- **Mock Go.** [Phiên](../backend/internal/modules/auth/session_test.go), [Google](../backend/internal/modules/auth/google_test.go), [email](../backend/internal/modules/auth/email_test.go), [limiter](../backend/internal/middleware/auth_test.go) và [mux](../backend/cmd/api/main_test.go) kiểm JWT sai thuật toán, chữ ký, iss/aud/exp, sub và session khác, phiên B với token A, thiếu identity, auto-link, provider/subject sai, provenance sai, notice mới/cũ/sai, DB và Auth lỗi, timeout, reuse đồng thời, logout lặp và provider lỗi sau revoke. Kiểm lỗi không lộ dữ liệu thử, strict JSON/cap và 429 không trừ IP hoặc tiêu challenge khi subject hết lượt. Hồi quy upload, guard, policy và lexical dùng dữ liệu giả.
- **PostgreSQL 16, PostgREST 18.0 trên runner.** [Fresh và upgrade](../backend/tests/schema.sh) chạy đến 011 với Auth giả. Upgrade nạp 10 bảng ở 008, so dữ liệu ngay sau 009. [Ma trận ACL](../backend/tests/grants.sql) sau từng migration, probe default privileges và [HTTP](../backend/tests/permissions.py) gồm ba RPC mới. 28 phép thử × 3 nhóm × 2 DB, 168/168 bị chặn đúng 42501 và 401/401/403. [Fixture SQL](../backend/tests/sessions.sql) so nguyên row phiên, binding và user trước/sau refresh, kiểm TTL, FK, rollback khi đụng unique sau revoke/audit, audit và login mới. [Tranh chấp](../backend/tests/session_race.py) đợi pg_blocking_pids xác nhận chờ khóa, kiểm refresh đua logout, ban, DELETING và refresh khác trên hai DB. Ban và delete dùng UPDATE trạng thái mô phỏng giao dịch quản trị, chưa triển khai API quản trị tương lai. Không có reservation khi bị chặn.
- **Supabase Auth thật, DB ứng dụng biệt lập.** Kho Private nhánh `poc/kiem-tra-phien`, commit `db9a585`, run `52337394035`, job `161871637181`, nguồn API ghim `effd28d`. Go gọi trực tiếp handler. Chỉ Auth đi ra Supabase. Transport thử chuyển RPC sang PostgREST của runner, mô phỏng bảng auth bằng ID của tài khoản tổng hợp và phiên vừa xác minh, nạp binding và admission thử vào DB đó. Một tài khoản email mới. Login 200 với JWKS thật, Admin identity đúng, expires_in=900. Refresh 200, token xoay, owner, session_id và hạn ứng dụng khớp, expires_in=900. Logout local 204. Guard từ chối JWT cũ 403, refresh ứng dụng 401, exchange trực tiếp với credential vừa xoay trả 400. Xóa đúng tài khoản thử, GET lại 404. Không dùng kết quả này để kết luận về Google, admission thật, gateway Data API, race trên Supabase hoặc proxy Render.
- **Chi phí.** Trước phép thử, Supabase Free 13/50.000 MAU, DB 28/500 MB, egress 0,05/5 GB. GitHub Pro 0 USD/tháng, compute trước/sau 0,20 rồi 0,21/18 USD, storage hiển thị 0/2 GB. Dashboard sau job Private ghi 1,73 USD dùng chung được bù đủ. Job Private 88 giây, 0 artifact, ba secret tạm đã gỡ, API kho xác nhận còn 0. [Runner chuẩn cho repo public](https://docs.github.com/en/billing/concepts/product-billing/github-actions) miễn phí. Không phát sinh khoản phải trả theo số liệu đã kiểm. Không dùng phút CI thay giờ công.

**Bàn giao.** Ngày 14–15 dùng contract trên với mock. Muốn thử xuyên tầng trên host phải kiểm tương thích và được phép áp 009–011, triển khai backend tương ứng rồi kiểm lại. Ngày 45 và 58 chạy lại fixtures trên candidate, mở rộng race với RPC ban/delete thật theo lịch, kiểm proxy, Google thật và gateway Supabase toàn catalog khi đủ điều kiện. Giữ G09 chờ môi trường phục hồi độc lập. Giữ `upload_allowed=false`, `playback_allowed=false`, `reconciled=false` theo lần đối soát gần nhất, không gọi Cloudinary, không seed, không mở tester. Chưa có số giờ cũ hoặc giờ/ngày đã chốt. 60 ngày vẫn là mục tiêu có điều kiện. Không triển khai Android hoặc chuyển ngày.

## Ngày công 14 · Phiên Android và cách ly tài khoản

Bắt đầu từ `feat/auth-session` sạch tại `31f28e5`, khớp GitHub. Nhánh `feat/android-session` do chủ dự án duyệt push và chạy Android CI. Không merge, ký release, deploy, thay DB hay gọi Cloudinary. Kiểm Billing trong Edge trước lượt chạy. GitHub Pro 0 USD/tháng, compute 0,21/18 USD, storage 0/2 GB, tổng 1,75 USD được bù. Repo public, Ubuntu chuẩn. Không chạy Gradle, test tự động hoặc emulator mới trên laptop.

### T01 và T11 trong phạm vi Android

- [Kho credential](../android/app/src/main/java/com/philong/zexen/data/session/CredentialStore.kt) lưu một blob AtomicFile ở noBackupFilesDir. AES-256-GCM AndroidKeyStore, IV 12 byte do provider sinh, tag 128 bit. Kiểm đọc lại sau ghi. Chỉ lưu refresh, owner, session ID, hạn tuyệt đối và cờ Google phục vụ hiển thị. Không xuất khóa. [Manifest](../android/app/src/main/AndroidManifest.xml) tắt backup, [quy tắc cũ](../android/app/src/main/res/xml/backup.xml) và [quy tắc mới](../android/app/src/main/res/xml/extraction.xml) loại cả cloud backup và device transfer. Chưa diễn tập chuyển dữ liệu giữa hai thiết bị.
- [SessionManager](../android/app/src/main/java/com/philong/zexen/data/session/SessionManager.kt) là nguồn phiên duy nhất. Đọc local không mở quyền. Chỉ công bố sau refresh 200 hợp lệ và ghi thành công. So owner, session và thời điểm hết hạn cố định, xét expires_in theo phản hồi. Refresh không gửi notice. Offline, timeout, lỗi ghi, mất ACK hoặc 503 không được coi là revoke. Lần thử có chủ đích có thể dùng lại binding cũ, tùy provider chấp nhận. Refresh 401 SESSION_INVALID đúng envelope mới dọn phiên. Không coi refresh là fresh login.
- [Mạng](../android/app/src/main/java/com/philong/zexen/di/NetworkModule.kt) tắt redirect và retry kết nối, chặn gửi lại ngầm trong cùng Call. Bearer chỉ đi tới API HTTPS đúng host, port và đường dẫn. Logout chụp credential cũ, dọn local trước khi gọi server, không refresh. Phân biệt 204, 503 AUTH_REVOCATION_PENDING có app_session_revoked=true và retryable=false, mất mạng và chưa xác nhận. Không tuyên bố thu hồi phía provider khi thiếu bằng chứng.
- [Retry và warm-up](../android/app/src/main/java/com/philong/zexen/data/remote/api/Retry.kt) dùng elapsedRealtime, một hạn tổng 90 giây tính từ trước health. Ready chỉ dùng phần còn lại. Lease tính từ đầu lần request thành công, policy đóng vẫn cho phép đăng nhập. Không mở playback hay upload. Mỗi lần thử lại thủ công là một ý định mới.
- [Xuất video](../android/app/src/main/java/com/philong/zexen/presentation/VideoScreen.kt) gắn owner và thế hệ media, kiểm trước khi nhận URI, progress, kết quả và lỗi. Hủy job, chờ dọn thư mục riêng trước khi công bố phiên kế. Không xóa URI nguồn. Chưa có repository nghiệp vụ, queue events, player, draft bền vững hoặc cache ảnh/video để kiểm thực tế. Các phần này phải dùng lại Owner, kiểm generation trước dispatch và trước ghi, không dùng token mới cho ý định cũ.

### Bằng chứng kiểm tra

- [Workflow Android](../.github/workflows/android.yml), [run 52374166729, job 161997845550](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52374166729/job/161997845550), `d1afd42d29207123c47437564a88986145f58761`. Lint, testDebugUnitTest, assembleRelease, kiểm manifest release và lockfile, assembleDebug và assembleDebugAndroidTest đạt. Không thay version catalog, toolchain hay lockfile. Không chạy job ký. SHA-256 APK debug HTTP biệt lập `d7159e4b9fac5580d48b5d24f6db2b19e8338bb151f18c5bd72156e18bc3b9e6`. Artifact sandbox giữ một ngày.
- JVM 28/28, không skip. Email 2, Google 2, NetworkModule 1, MediaChecks 4, [SessionTest](../android/app/src/test/java/com/philong/zexen/SessionTest.kt) 13, [WarmUpTest](../android/app/src/test/java/com/philong/zexen/WarmUpTest.kt) 6. HTTP do interceptor giả lập, không có kết nối tới nhà cung cấp trong các phép thử này. Có đăng nhập, đăng ký, Google mock, 20 request song song dùng một lần refresh, token hết hạn sau 17 giây theo fixture, 401 lặp, logout trong lúc refresh, đăng nhập trả muộn, hủy một waiter, cùng user phiên mới, callback bỏ qua cancellation, logout 204/503/offline/timeout, từ chối owner/session/expiry sai, ghi thất bại, không replay multipart và chặn host giả, scheme, port, URL ngoài và endpoint công khai. Kiểm retry 1/2/4 giây có jitter, Retry-After, mã quota, lỗi không JSON và deadline. Đồng hồ giả cho 85 giây health cộng 5 giây ready bị từ chối tại mốc 90 giây, 4.999 ms ready đạt. Có kiểm timeout coroutine thật và lease hết sau 60 giây kể từ lúc gửi.
- Android 35 x86_64 cloud, AVD cấu hình Pixel 4. Ba lần chạy instrumentation, 2 + 1 + 1 lượt đạt, 3 phương thức test phân biệt. [KeystoreTest](../android/app/src/androidTest/java/com/philong/zexen/KeystoreTest.kt) kiểm khóa không xuất được, IV mới, sửa IV/ciphertext/tag, mất khóa, blob cụt, FLAG_ALLOW_BACKUP tắt. [RestoreTest](../android/app/src/androidTest/java/com/philong/zexen/RestoreTest.kt) tạo blob bằng credential sinh lúc chạy, force-stop package thử, tiến trình mới chưa có owner trước refresh, khôi phục và xoay thành công, sửa tag rồi kiểm dọn blob. Kiểm thêm job ghi tệp mô phỏng export bị hủy, callback không được áp dụng, dọn thư mục riêng và giữ tệp nguồn giả khi logout timeout. Không chạy encoder bằng phép thử này. Auth vẫn là fixture.
- Đã sửa lỗi đường dẫn adb ở run 52365332813, chờ AVD quá hạn ở 52366706823, [khai báo nguồn Kotlin](https://developer.android.com/build/migrate-to-built-in-kotlin) ở 52368665481 và đường dẫn isolated.ini ở 52369272540. Nguồn HTTP thử chỉ chọn cho debug với `-PisolatedHttp`. Release luôn lấy src/live. CI kiểm package debug tách riêng.

### Pixel 4 đang bật · Android 10 API 29

ADB thủ công trên emulator-5554, 1080 × 2280, 440 dpi. Chỉ cài debug `com.philong.zexen.sandbox` từ cloud sau khi đối chiếu digest ZIP và SHA-256 APK. Không cài đè hoặc xóa dữ liệu gói gốc. Sau kiểm tra đã trả night mode về no và font_scale về 1.0, kiểm checksum trước khi gỡ riêng hai lượt cài sandbox theo quyền chủ dự án. Danh sách package Zexen cuối chỉ còn `com.philong.zexen`. [HTTP giả lập](../android/app/src/sandbox/java/com/philong/zexen/di/ClientModule.kt) dùng lỗi UnknownHost rồi health và ready đóng cả hai quyền. Không dùng tài khoản người dùng hoặc đăng nhập Google. Không coi phép thử là mất mạng vật lý.

- APK `0b012ed` từ [run 52369272540](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52369272540), SHA-256 `aa076fee19d0e86b6b0fa6c8f9b4fca12ef7c55d74c1da8aa6c3faf4abaf8a22`. Build đạt trước khi bước AVD lỗi. So màn hình Đang kết nối trong HTML gốc mở bằng Edge với ảnh loading Pixel 4. Cùng cụm căn giữa, vòng tiến trình, dòng 90 giây và nút Hủy. Kiểm offline → Thử lại → Bắt đầu → đăng nhập email giả → Tài khoản. File no_backup/session 225 byte, rw-------. Đổi cỡ chữ 130% vẫn giữ tài khoản, xác nhận hiển thị đủ nội dung và hai nút. Logout pending hiển thị đúng thông báo Đã thoát Zexen, không tuyên bố provider đã thu hồi. no_backup trống, lọc log theo PID trong lượt kiểm không thấy Bearer, tên trường credential hoặc FATAL EXCEPTION. Đây là quan sát có giới hạn. Đối chiếu thêm cấu trúc HTML của logout, chưa so trực tiếp tất cả màn hình ở hai chế độ trong Edge.
- Phát hiện bàn phím che một phần nút Đăng nhập và thanh trạng thái chữ tối trên nền tối. Sửa điều chỉnh kích thước khi mở IME, ẩn ảnh trang trí trong lúc nhập, đặt màu thanh trạng thái theo theme, dùng [Material Symbols Rounded](https://github.com/google/material-design-icons) cho mất mạng, dịch vụ và khóa. [Run 52370526193](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52370526193) kiểm `6122649` sau khi sửa AVD. [Run 52372905043](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52372905043) kiểm `add2fe6` sau chỉnh IME và thêm kiểm dọn file. Hai lượt đều đạt.

- APK `d1afd42` từ run cuối, checksum khớp. Trên giao diện tối, ảnh mới khi IME đang mở cho thấy ẩn cụm ảnh và hiển thị đầy đủ nút Đăng nhập phía trên bàn phím. Đã kiểm loading và thao tác thử lại. Không dùng ảnh chụp sau thao tác Back đến muộn để kết luận đã hủy warm-up thủ công. Kiểm cancellation bằng coroutine ở JVM. Không đưa ảnh có ô nhập vào repo hoặc artifact.
- Giới hạn thiết bị. Lệnh mở ứng dụng có lần timeout, ảnh có lúc còn hiển thị màn cũ trong khi IME đã nhận focus. Thanh trạng thái tối vẫn khó đọc dù đã yêu cầu biểu tượng sáng. Giờ trên thanh này đứng ở 12:05 trong khi giờ hệ thống qua adb khác. Ở màn hình Display của chính Android trong chế độ tối cũng không đọc được thanh trạng thái. Chưa đủ căn cứ kết luận nguyên nhân. Chưa xác nhận bằng TalkBack hoặc kiểm export video thật dưới phiên mới. Không khởi động thêm hoặc khởi động lại emulator.

### Bàn giao có điều kiện

T01/T11 có bằng chứng ở mức hợp đồng Android, mock HTTP và runtime biệt lập. Chưa nghiệm thu trọn ngày ở phần đối chiếu và tương tác UI trên Pixel 4. Ngày 15 dùng lại SessionManager và trạng thái logout, kiểm lại cấu hình tối, hủy, font lớn, IME, TalkBack, notice và recovery. Ngày 29 kiểm luồng xuyên tầng, A/B khi có queue, draft và cache thật. Ngày 45 lặp ma trận auth/owner, proxy, lỗi đầu vào, retry và mất ACK. Ngày 46 kiểm lại trạng thái từng màn, font và accessibility. Ngày 58 chạy lại trên candidate cuối. Không suy rộng fixture sang Auth thật, Render, gateway, Google hay cấp quyền mở tester. Muốn kiểm host thật cần xác minh tương thích 009–011 và quyền áp dụng, duyệt deploy backend, kiểm quota và dùng tài khoản thử riêng. G03, G06, G08, G09 và các gate còn chờ giữ nguyên. Không mở policy, không seed, không chuyển sang ngày tiếp theo.

Chưa có nhật ký đủ để tách giờ công thực. Riêng khoảng chờ CI cuối đo trực tiếp qua ba lượt chờ liên tiếp là 303 giây, không phải tổng thời gian chờ hoặc giờ công. Giữ 60 ngày là mục tiêu có điều kiện.

## Ngày công 15 · Đăng nhập, thông báo và hỗ trợ tài khoản

Từ `feat/android-session` sạch tại `8428f3863f3f15b845cca5c3f59532adb6f66cd7`, khớp origin. Chủ dự án cho phép push `feat/android-notice`, chạy lại Android CI, gỡ riêng sandbox mới sau đối chiếu checksum và dùng fixture vì chưa chốt notice. Edge Billing trước khi chạy cho thấy GitHub Pro 0 USD/tháng, compute 0,21/18 USD, storage 0/2 GB, gross 2,04 USD được bù đủ. Repo public, Ubuntu 24.04 tiêu chuẩn. Không ký phát hành, merge, deploy, áp migration, thay khóa, seed, mở tester hoặc gọi dịch vụ media. Laptop chỉ soạn và rà mã, quản trị, Git và ADB thủ công. Không chạy Gradle, test tự động, backend, DB hay emulator mới trên laptop.

### Ma trận T01 và T11

| Tình huống | Cách kiểm và phạm vi kết luận |
|---|---|
| Email | [Biểu mẫu](../android/app/src/main/java/com/philong/zexen/presentation/auth/EmailScreen.kt) kiểm định dạng thường gặp, mật khẩu ít nhất 8 điểm mã, username ASCII 3–20, tên hiển thị NFC 1–50. Máy chủ quyết định tính hợp lệ cuối cùng. Lỗi sai thông tin chung, trùng username tại trường. [DTO](../android/app/src/main/java/com/philong/zexen/data/remote/api/AuthApi.kt) đăng nhập chỉ email và mật khẩu khi chưa yêu cầu bản mới. Đăng ký cần thêm mã mời, username, display_name, notice_version. HTTP 201 khi đăng ký, 200 khi đăng nhập. |
| Google | [Credential Manager](../android/app/src/main/java/com/philong/zexen/presentation/auth/GoogleSignIn.kt) dùng SHA-256 nonce. Mỗi lần chọn lại xin challenge mới, từ chối quá 600 giây. Không dùng email liên kết. [ViewModel](../android/app/src/main/java/com/philong/zexen/presentation/auth/EmailViewModel.kt) phân biệt thiếu lời mời, chưa duyệt và yêu cầu notice. Chỉ thêm mã mời và username ở bước gia nhập. Tài khoản chọn khác phải bắt đầu lại. [HTTP thử](../android/app/src/sandbox/java/com/philong/zexen/di/ClientModule.kt) so digest và lấy nonce một lần. Không chứng minh chữ ký Google, Supabase, provenance hoặc collision thật. |
| Đồng ý | [Live](../android/app/src/live/java/com/philong/zexen/AuthOptions.kt) chưa có version và nội dung được duyệt. Đóng đăng ký và nhận lại notice, chỉ giữ đăng nhập đã duyệt không cần nhận lại. [Sandbox](../android/app/src/sandbox/java/com/philong/zexen/AuthOptions.kt) dùng riêng sandbox-v1. Đọc, tick và gửi là ba thao tác riêng. Đổi email, mã mời, luồng hoặc gửi lại phải xác nhận lại. Khi 403 NOTICE_ACCEPTANCE_REQUIRED kiểm details.current_notice_version, bản lạ yêu cầu cập nhật APK. Refresh không gửi version. |
| Phục hồi và xóa | Email chưa xác minh quyền sở hữu. Không đặt lại bằng email tự khai. Xác minh qua cuộc trò chuyện mời gốc, thu hồi phiên cũ trước cấp lại. Google tự xử lý khôi phục tài khoản Google. Chỉ mở ứng dụng Zalo, không chọn người nhận hay gửi tin. Cài đặt cho đọc lại, liên hệ và đăng xuất. Chưa có xác nhận operator. |
| Lỗi và phiên | Không tự gửi lại POST. Phân biệt offline, timeout, 429 kèm thời gian chờ, 503 và kết quả đăng ký chưa rõ. [SessionManager](../android/app/src/main/java/com/philong/zexen/data/session/SessionManager.kt) dùng owner/generation, hủy tác vụ, phân biệt logout 204, provider pending, offline và chưa xác nhận. Giữ Keystore, quy tắc loại backup, refresh single-flight, warm-up 90 giây và policy đóng. Không đưa mật khẩu, mã mời, nonce hay token vào navigation hoặc saved state. |

### Bằng chứng phía máy chủ

Rà mã hiện có và đối chiếu sổ Ngày 5, 6, 12, 13. Không chạy lại backend trong phiên. [Email](../backend/internal/modules/auth/email.go) và [Google](../backend/internal/modules/auth/google.go) còn dùng poc-email-v1 và poc-google-v1. [admit_user](../backend/migrations/003_auth_rpc.sql) kiểm đúng version, ghi notice_version và notice_accepted_at cùng user trước mở phiên. [finish_google](../backend/migrations/005_google.sql) phân nhánh admission và login. [open_app_session](../backend/migrations/011_sessions.sql) khóa user, kiểm binding, từ chối bản sai hoặc thiếu khi đổi bản, cập nhật trước INSERT phiên. Đối chiếu [test auth](../backend/tests/auth.sql), [refresh](../backend/tests/sessions.sql), [upload](../backend/tests/upload.sql) và [CI backend trước](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52337879299). Upload kiểm notice trước reservation. Cần đồng bộ cả Go và SQL kiểm upload khi đổi version. Chưa chứng minh host thật đã có 009–011 hoặc backend mới. Cần kiểm tương thích, quyền migration, deploy, quota và tài khoản thử riêng trước kiểm xuyên tầng.

### Cloud Android

[Workflow](../.github/workflows/android.yml) chỉ thêm nhánh vào trigger và ba bước kiểm biệt lập, in chứng thư debug. Giữ ký phát hành trên main có reviewed_sha. Cả hai lượt lint, testDebugUnitTest, assembleRelease, kiểm manifest và lockfile, assembleDebug và assembleDebugAndroidTest với -PisolatedHttp đạt. Job ký bỏ qua. Không đổi catalog, lockfile hay toolchain. Mỗi lượt JVM 29/29 không skip, gồm Email 3, Google 2, NetworkModule 1, MediaChecks 4, Session 13 và WarmUp 6.

- [Run 52380582418, job 162019765693](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52380582418/job/162019765693) kiểm `98d6bbfe05264d5566209f3292dc4573293f8af3`. Android 35 x86_64 cloud cấu hình Pixel 4 đạt 8 + 1 + 1 lượt. SHA-256 APK debug `ffbebad58235ef4e2306f08407f7da0a4d6d7da219a7f29608d62c2b96880ebb`.
- [Run 52381804582, job 162023981382](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52381804582/job/162023981382) kiểm `5d38ba77dc19ba5a388d0ca4327a3ddde7b58518`. Android 35 đạt 11 + 1 + 1 lượt, 12 phương thức phân biệt. [AdmissionTest](../android/app/src/androidTest/java/com/philong/zexen/AdmissionTest.kt) có 9 ca. Hai ca Compose kiểm đăng ký, đổi email bỏ tick, hỗ trợ thiếu Zalo, đọc lại, hủy đăng xuất, IME và tạo lại saved state. Bảy ca gọi ViewModel với HTTP giả và kho trong bộ nhớ, kiểm notice cũ/mới/lạ, không đồng ý, mã sai/hết hạn/đã dùng, username trùng, từ chối quyền, 429 sau 12 giây theo header, 503, offline, timeout, hủy chọn, đổi tài khoản, sai nonce, submit đôi và callback cố tình trả muộn sau khi đổi sang email. Các mã mời bị từ chối là nhánh fixture cùng lỗi chung, không thực thi tranh chấp DB. GoogleChoice và exception giả, không gọi trình chọn thật. [KeystoreTest](../android/app/src/androidTest/java/com/philong/zexen/KeystoreTest.kt) kiểm lưu và sửa blob. [RestoreTest](../android/app/src/androidTest/java/com/philong/zexen/RestoreTest.kt) cùng một phương thức chạy hai pha qua force-stop, tách biệt với phép thử tạo lại màn hình. SHA-256 APK debug `7fb40a5daca547c291a762347d35d4026948820b325a6689d08bd40613701b8f`.

### Pixel_4 API 29 · ADB thủ công

Xác minh digest ZIP GitHub, SHA APK, package com.philong.zexen.sandbox, debuggable và chứng thư Android Debug khớp từng log trước cài. Hai chứng thư khác nhau. Đối chiếu SHA của base.apk trước mỗi lần gỡ riêng sandbox đã tạo. Cuối phiên chỉ còn com.philong.zexen, night no, font_scale 1.0. Không đụng dữ liệu gói gốc. Ảnh lưu ngoài repo.

- 98d6bbf có lần Android báo start timeout và kill trước attach. Mở lại, kiểm PID, focus và ảnh mới. Offline giả → Thử lại → Bắt đầu → Đăng nhập → Tạo tài khoản. Năm trường, checkbox ban đầu trống, cuộn tới cuối notice, Mở Zalo không có ứng dụng và hiện đường lui, Đã đọc rồi tick riêng, thiếu trường vẫn khóa nút.
- 5d38ba7 cũng có am start timeout nhưng sau đó xác định được PID và focus đúng. Offline → Thử lại → Bắt đầu → Đăng nhập. IME ở mật khẩu ẩn ảnh và thấy trọn nút đăng nhập. Hủy bộ chọn Google mô phỏng, mở lại tới Hoàn tất hồ sơ, quay lại chọn thành viên → Cài đặt. Tăng chữ 130%, đọc lại sandbox-v1. Dùng Display bật tối vì lệnh night yes ban đầu vẫn trả no. Kiểm hỗ trợ, lỗi thiếu Zalo, quay lại, hủy hộp thoại rồi xác nhận đăng xuất. Hiện Đã thoát Zexen với thu hồi provider chưa xác nhận, no_backup trống. Về đăng nhập, Tab vào email, nhập chuỗi sai thấy lỗi tại trường, Next tới mật khẩu theo inputType 0x8081, nút nằm trên IME. Lọc theo PID lần này không thấy mẫu token, mã mời, password= hay FATAL EXCEPTION. Không coi là kiểm toàn bộ log.
- Sau force-stop sandbox, mở lại thấy offline. Thử lại rồi Back về launcher, mở lại thấy Bắt đầu. Chưa xác nhận bấm hủy đúng lúc warm-up trên máy. JVM kiểm cancellation và deadline riêng. Thanh trạng thái tối khó đọc cả ở Display Android và Zexen, đồng hồ vẫn 12:05 dù date qua ADB khác. Chưa quy nguyên nhân. Không thấy TalkBack trong danh sách package hoặc dịch vụ đang bật. Chưa nghe TalkBack, chưa xác nhận toàn bộ thứ tự focus hay chuyển dữ liệu giữa thiết bị.
- Đối chiếu mã HTML gốc của login, register, onboard, accept, help, notice, settings, logout, offline và pending với cấu trúc Compose và ảnh các trạng thái đã nêu. Không có mẫu riêng cho bộ chọn fixture, nhánh thiếu ứng dụng Zalo hay nội dung notice chính thức. Edge chặn công cụ truy cập file://, chưa đối chiếu render trực tiếp đủ hai theme. Không sửa demo, không dùng ảnh cũ.

### Bàn giao có điều kiện

Chưa nghiệm thu trọn Ngày 15. Giữ G03/G06/G08/G09 và các gate đang chờ. Ngày 16 chưa bắt đầu. RPC ngân sách và slot có thể kiểm biệt lập khi được phép, không phụ thuộc bản notice thật. Ngày 20 phải nhắc lại notice trước upload và kiểm phiên bản hiện hành phía server trước tác động bên ngoài. Không dùng tick local làm quyền. Giữ upload_allowed=false, playback_allowed=false và reconciled=false. Ngày 29 kiểm host và đổi A/B với nghiệp vụ thật. Ngày 45–46 kiểm lỗi, mất ACK, retry, vòng đời, font, focus, TalkBack và ảnh render. Ngày 50 kiểm E2E trên RC với hai tài khoản, đăng nhập mới và cũ, refresh, logout, offline, process death, đổi tài khoản và xóa có hỗ trợ. Ngày 58 chạy lại trên candidate. Trước tester Ngày 53–60 cần nội dung được duyệt khớp vùng, giới hạn provider và retention thực, version đồng bộ, xác nhận operator nhận thử qua kênh mời, Google thật khi hết hoãn và đủ các gate. Chưa gửi tin ra ngoài.

Không có nhật ký đủ để tính giờ công thực hoặc tổng chờ. Hai khoảng chờ CI được đo riêng 48 + 48 giây. Không lấy thời lượng runner thay giờ công. Giữ mục tiêu 60 ngày có điều kiện.

## Ngày công 16 · Ngân sách và slot tải

Bắt đầu từ `feat/android-notice` sạch tại `0f14cc6820497b79007c978a913e7bc879f06eec` trùng origin. Tạo `feat/upload-budget-recovery` sau khi kiểm tra tên còn trống. Edge Billing trước khi chạy cho thấy Pro 0 USD/tháng, compute 0,21/18 USD, storage 0/2 GB, Actions 2,13 USD được bù đủ. GitHub API báo public. [Backend](../.github/workflows/backend.yml) ubuntu-24.04, contents read, không lưu credential checkout, không dùng secret dịch vụ hoặc xuất artifact. Render chỉ main, Android không nhận nhánh này. Laptop chỉ đọc, sửa, quản trị và Git. Không tạo PR, merge, deploy, chạy kho Private, đổi key, áp migration thật hoặc thay policy. Không gọi Cloudinary, Render, Supabase thật. Giữ hai quyền media và reconciled đóng, notice thật chưa duyệt.

[012](../backend/migrations/012_budget.sql) nối tiếp 011. Khóa (90101,1) trước khóa owner, usage UTC và request. Lưu reserved_at đầu tiên, usage_day từng lần và token riêng, tạo trước inventory 2 tệp VIDEO hoặc 1 AVATAR dưới avatar_version của user. Giới hạn chung một lease/user và hai/service qua ngày, lease 4 phút. Mỗi loại được 5 ý định trong (now−1h,now]. Chi phí giữ chỗ gồm payload khai báo và tối đa 65.536 byte bao mỗi file. Mốc tăng theo tổng byte thân multipart mà transport đọc và số lần gọi, lấy max từng chiều khi ACK lặp hoặc đảo thứ tự. Đây là số liệu ứng dụng, chưa đo số byte TCP đến provider hay credit thực. Crash giữa hai mốc có thể thiếu delta, giữ phần chưa rõ để operator đối soát.

Review service_role tin cậy, không route client. Lấy thêm (90101,4) sau (90101,1), sinh UUID và giờ DB. Dùng đúng một snapshot Free credits, cửa sổ 720 giờ, measured_at và review tối đa 24 giờ. Operator cung cấp upload_bytes/upload_calls **trước** trừ cam kết, reflected_bytes/reflected_calls là phần delta đã phản ánh trên cùng tập ngày còn lưu. Phải đối chiếu khi thay retention. Thiếu mốc coi như 0 để giữ dư an toàn. Trừ delta còn lại và phần chưa tiêu của attempt chưa giải quyết. Không cộng các snapshot rolling. Ngưỡng 15/25 cảnh báo, 20/25 hoặc dự báo >20 dừng cả hai. Khi cho phép playback riêng trả UPLOAD_BUDGET_PAUSED, khi đóng cả hai trả DEMO_BUDGET_PAUSED. Cả hai 503 không retry. Không mở chỉ vì sang ngày. /ready 200 cả khi đóng nếu DB khỏe, no-store, TTL 60, lỗi DB 503.

| Ma trận | Bằng chứng biệt lập |
|---|---|
| T03, T11 | [usage.sql](../backend/tests/usage.sql) kiểm thiếu, lệch đơn vị, sai cửa sổ, chưa đối soát, cũ, 14,999/15/19,9/20 và dự báo 20,001. [upload.sql](../backend/tests/upload.sql) kiểm notice, cùng khóa, conflict, 90→50→100 lặp chỉ cộng 100, tồn 1 call không cấp video, 5/giờ, biên hết cửa sổ và retry. [Tranh chấp](../backend/tests/budget_race.py) dùng barrier, các kết nối psql riêng, ba review có UUID khác nhau, ba request cùng owner chỉ một được cấp, hai owner khác tranh slot cuối chỉ một được cấp. |
| T14 | `f332cd2` chưa có trigger. [7eeab2d](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52387707818/job/162044079743) lỗi review khi còn đúng một call. [395344b7bc7c65e935d0e73f04c83fa77571112e](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52388540633/job/162046893019) đạt 45 test Go cấp cao nhất với race, 0 skip, verify, lint, vet, build, process, schema fresh/upgrade, kiểm grant sau từng migration, PostgREST 34×3×2=204 lần bị chặn đúng 42501. |

Chưa chứng minh provider snapshot khớp thực tế, chi phí CDN ngoài app hoặc quota demo. Kiểm thêm rollover UTC thật và drift giữa mốc đo với review. Bàn giao cho avatar Ngày 36 và quota Ngày 44/53. G05 còn chờ.

## Ngày công 17 · Upload video và trạng thái

[Upload](../backend/internal/modules/videos/upload.go) dùng lại luồng MultipartReader, NextRawPart, LimitReader, Pipe. Đọc hai field rồi hai file, đảo trong cặp được. Hash trên byte thật, probe không forward. Khai báo, NFC và fingerprint theo C05/C06. Cùng semaphore reader cho discard và tạo mới. DB xác định ý định mới hay replay trước file. Mỗi file thành công ghi upload_progress trước bước kế tiếp. Khi dừng, đóng pipe và body, chờ sender rồi fail_upload với context riêng 5 giây. Giữ quyền owner, session, binding, notice và policy trong RPC. Không có endpoint avatar.

| Ma trận | Kết quả |
|---|---|
| T03 | [TestUploadFlow](../backend/internal/modules/videos/upload_test.go) và [inspect](../backend/internal/lib/cloudinary/inspect_test.go) kiểm đảo thứ tự, thiếu, trùng, part lạ muộn, transfer encoding, truncated, hash, replay sai không cleanup, provider lỗi, 50 MiB và 512 KiB đúng biên/+1, duration 0/60.000/60.001 ms, kích thước, H.264/AAC, HDR/không rõ, moov, Range và redirect. TLS 20 giây, idle 30 giây. Tổng 180 giây giữ theo mã, không đo lại đủ 180 giây trong lượt này. |
| T03, T11 | [Tích hợp](../backend/internal/modules/videos/postgrest_test.go) dùng JWT ký tạm, JWKS giả, handler Go, proxy runner đến PostgREST 18.0 và PostgreSQL 16. Giả hàm gửi và inspect. Tạo 201, replay 200, part thêm 400, đổi hash khai báo 409, header trùng 422, GET 200 SUCCEEDED. Đúng 2 lần gửi, một video, counter 1. SQL chặn commit sau revoke, ban, DELETING, đổi binding sau đóng phiên, hết lease và DELETED. Kiểm ACK mất, hai job và avatar cũ. 202 và kiểm status khác owner có fixture riêng. |
| T14 | [6fc5afe1918f4130154d4fe3561b95dbf08d05ed](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52389032137/job/162048560427) đạt verify, 0 lỗi lint, vet, 45 test Go với race, thêm 1 test tích hợp mỗi DB, 0 skip. Fresh và upgrade, 204 lần từ chối trực tiếp, build và đo tiến trình đạt. |

Chưa chứng minh mạng Render, provider thật, rotation trên thiết bị hoặc giao diện CancelPending. Bàn giao cho Ngày 19–20 và 45. Chưa đóng G04.

## Ngày công 18 · Dọn tài sản và phục hồi

[013](../backend/migrations/013_cleanup.sql) dùng claim_cleanup, check_cleanup, finish_cleanup, retry_cleanup và claim_embedding. Giữ thứ tự khóa (90101,1) rồi (90101,2) khi cần phục hồi, (90101,3) riêng cho embedding. Không giữ transaction qua provider. [Dispatcher](../backend/internal/jobs/dispatcher.go) gộp trigger khi đang chạy, startup và request nghiệp vụ, tuần tự ≤5, primitive nội bộ quản trị ≤20, không có route công khai hoặc cron. Cleanup 30 giây/lease 120 giây, hủy và đợi khi tắt. Embedding 15 giây/lease 120 giây mới dùng callback fixture ở mốc này.

| Ma trận | Kết quả |
|---|---|
| T03, T11 | [cleanup.sql](../backend/tests/cleanup.sql) đối soát theo key, token, phiên bản và lease. Chưa thấy lần đầu giữ pending, thấy muộn phải kiểm phiên bản trước destroy. Callback cũ không đổi trạng thái attempt 2. Hết lease đợi lại, tối đa 4 lần với 1/5/30 phút và Retry-After dài hơn của Cloudinary. FAILED giữ identity. Chỉ admin có phiên hợp lệ, xác nhận đã sửa, đúng updated_at và key mới được mở lại, có audit. AUTH_USER cần UUID, marker đúng chủ, inventory đóng và không còn user ứng dụng. Không dựa vào email. |
| T03, T12 | [Adapter giả](../backend/internal/lib/cloudinary/cleanup_test.go) kiểm lookup, lệch phiên bản, từ chối trước destroy, 503 và lỗi destroy. [Worker](../backend/internal/jobs/dispatcher_test.go) kill tiến trình con trước/sau hiệu ứng DELETE Auth giả, mất ACK rồi tra lại. Không phải kill Cloudinary thật. [Tích hợp](../backend/tests/permissions.py) SIGKILL tiến trình Go sau reserve, sau nhận tệp đầu, trước và sau commit trên từng DB. Ba ca trước commit giữ 2 intent rồi mô phỏng kết quả destroy qua RPC, sau commit giữ SUCCEEDED, không cleanup. Không đo byte mất khi kill giữa tệp. usage_unknown giữ phần chưa xác định qua review đến khi operator xác nhận reconciled_attempts. |
| T14 | [6521e33](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52389601091/job/162050526229) lỗi kiểm retry. Tách câu lệnh ghi và đọc audit để kiểm snapshot mới. [fe698e445b9d384bf3b962bbba6e0ce20ce2f7c4](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52390011574/job/162051875203) đạt go mod verify, lint, vet, 49 test cấp cao nhất với race, 2 lượt tích hợp, 0 skip, build và kiểm process. PostgreSQL 16 + pgvector 0.8.2 + PostgREST 18.0 qua bash tests/schema.sh, fresh và upgrade dữ liệu trước 009. Kiểm ACL sau từng migration, 39×3×2=234 yêu cầu trực tiếp bị chặn 42501. Mỗi DB 5 kết nối tranh cleanup, 5 tranh embedding, mỗi loại chỉ một đạt. |

Giới hạn còn lại gồm phản hồi provider thật, độ trễ tài sản vượt khoảng quan sát, crash tại destroy Cloudinary, diễn tập deploy chồng và vận hành không traffic. Hai lần không thấy cách nhau ít nhất một phút là quy tắc fixture, chưa bảo đảm không xuất hiện muộn hơn. Cần xác minh trước mở thật. Bàn giao Ngày 19–21, 36, 42–45 cho inventory, quản trị, quota và thử lỗi. Ngày 50 và 58 chạy lại trên candidate, Ngày 53–54 kiểm corpus, usage mới và maintenance không traffic. Trước tester 53–60 cần operator, notice, quota, host, backup/restore và gate liên quan. Chưa mời tester. Không có nhật ký đầy đủ tách giờ công và thời gian chờ, không quy đổi thời lượng Actions thành giờ công. Giữ mục tiêu 60 ngày có điều kiện.

Hồi quy chung 16–18. [0161681](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52390509776/job/162053545388) dừng ở staticcheck do hai vế kiểm lặp giống nhau. Đổi sang vòng lặp hai lần. [86f5647a07bc4cae59e9490f64545d5292a92966](https://github.com/Nguyen-Phi-Long-702/Zexen/actions/runs/52390669337/job/162054081384) đạt lại 49 + 2 lượt, không skip, đủ lint, vet, race, build, process, hai DB, 234 lần từ chối, 8 lần SIGKILL upload. Kiểm thêm snapshot sai cú pháp, 5 avatar rồi từ chối lần 6 nhưng video vẫn được cấp sau hết lease. Limiter trong process chỉ trừ sau khi DB xác nhận intent mới. Không coi các lượt trên là nghiệm thu production. Chủ dự án đã mở rộng phạm vi tiếp tục từ Ngày 19.
