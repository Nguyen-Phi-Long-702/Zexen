# Zexen · Phạm vi bắt buộc và nghiệm thu

Đối chiếu `ZEXEN_PROJECT_ANALYSIS_REVISED.md` v1.6 (§2–3, §7, §10–12, F) và `ZEXEN_DETAILED_PROJECT_PLAN.md` (§1, §3–5). Hai nguồn nằm ngoài repo. [Sổ kiểm chứng](kiem-chung.md) ghi đầu vào và bằng chứng thực tế. Tất cả ô dưới đây còn mở.

## Quỹ giờ

Một người làm tuần tự 2–3 giờ/ngày công. Mục tiêu 60 ngày cho phép 120–180 giờ. Phân bổ 57 × 2,5 giờ + 36 giờ dự phòng = 178,5 giờ. Ước lượng gồm 25% dự phòng là 158,75–241,25 giờ. Ở mức 2 giờ/ngày còn thiếu ít nhất 38,75 giờ. Chưa chốt ngày mở demo.

Tại ngày công 11, 30, 44 và khi vượt quỹ, đối chiếu giờ thực, giờ còn lại từng đầu ra và dự phòng chưa dùng. Ghi riêng thời gian chờ. Nếu vượt quỹ, trình phần thiếu để chủ dự án quyết định. Giờ vận hành sau khi mở thử tính riêng.

## Backlog và bài kiểm tra

API nghiệp vụ dùng tiền tố `/api/v1`. Chỉ tài khoản đã được tiếp nhận, còn phiên và đang hoạt động được dùng nghiệp vụ. Quản trị viên nhận quyền từ máy chủ. Các mốc dưới đây là ngày công dự kiến triển khai.

| Đầu ra | Ngày công | Kiểm tra bắt buộc trên bản nghiệm thu | Gate |
|---|---|---|---|
| M1 · Email và Google, lời mời, liên kết danh tính, phiên | 4–6, 13–15 | [ ] T01 · Kiểm tra hai cách đăng nhập, trùng email, thiếu lời mời, dùng lại nonce. Refresh đồng thời với logout hoặc ban không khôi phục phiên. | G03 |
| M2 · Feed dọc, snapshot, một player và tải trước có giới hạn | 22–24, 26, 28 | [ ] T02 · Thử lại cùng `creation_id` sau mất phản hồi, kiểm chủ cursor, quyền, hết trang, chuyển nền, âm thanh và callback cũ. | G04, G08 |
| M3 · Chọn clip, xuất SDR, JPEG, proxy, trạng thái và hủy | 7–9, 16–20 | [ ] T03 · Đo byte, thời lượng, codec, fast-start và Range. Thử mất mạng, khởi động lại, hủy và callback muộn. Không đăng lại video đã xóa, dọn tài sản thừa. | G04 |
| M4 · PUT/DELETE like, quan hệ và bộ đếm | 31 | [ ] T04 · Lặp 20 lần, mất phản hồi và xóa đồng thời. Đối chiếu giao diện với quan hệ duy nhất và số đếm không âm. | G06 |
| M5 · PUT/DELETE follow, hai bộ đếm và tín hiệu xếp hạng | 32 | [ ] T05 · Chặn tự theo dõi, thử lặp, ban và xóa đồng thời. Kiểm quan hệ, số đếm và tác động lên gợi ý. | G06, G07 |
| M6 · Hồ sơ, PATCH và thay avatar | 35–37 | [ ] T06 · Phân biệt thiếu trường, null và rỗng. Chặn sửa quyền. Ngắt lúc đổi ảnh, thử callback cũ và xóa tài khoản khi đang tải. | G06, G09 |
| M7 · Danh sách, chi tiết, ẩn, khôi phục và xóa video của mình | 19, 37 | [ ] T07 · So quyền chủ và người khác. Thử cả hai thứ tự ẩn của chủ và admin, mỗi bên chỉ gỡ cờ của mình. Xóa là trạng thái cuối. | G06, G09 |
| M8 · Sự kiện, sổ lượt xem ngày UTC, hồ sơ và gợi ý lexical | 10, 21–23, 25–28, 40 | [ ] T08 · Kiểm UUID, phiên tài khoản, mốc xử lý và loại trùng. Đối chiếu cosine chính xác cùng thứ hạng cho hai sở thích, đồng điểm, vector thiếu, cũ hoặc bằng 0. | G07 |
| M9 · Tìm video và người dùng bằng FTS/pg_trgm | 38–39 | [ ] T09 · Thử dấu tiếng Việt, chuỗi rỗng/dài, SQL injection, đồng điểm, chèn giữa trang, đổi truy vấn và cursor. Kiểm quyền, không lọc theo lịch sử feed 24 giờ. | G06 |
| M10 · API, lỗi, adapter, migration và RPC theo danh mục 21 bảng | 2, 4–6, 8–13, 16–19, 21–43 | [ ] T10 · Cài mới và nâng cấp, kiểm ma trận quyền, RLS, RPC sai chủ, JSON/multipart lỗi, chặn truy cập trực tiếp và rò khóa. | G03, G06 |
| M11 · Trạng thái tải, rỗng, lỗi, offline và phục hồi | 14–15, 20, 24, 26, 34, 37, 39, 44 | [ ] T11 · Kiểm từng màn khi host ngủ, DB tạm dừng, lỗi 4xx/503, hết quota và tiến trình bị dừng. Không lặp ghi sai ý định hoặc lộ cache/hàng đợi tài khoản trước. | G08 |
| M12 · Phân quyền, giới hạn tần suất, thông báo, admin ẩn/cấm, hỗ trợ xóa và backup | 2–6, 12–18, 41–44 | [ ] T12 · Thử vượt quyền, xác thực lại, tranh chấp, xóa khi không có truy cập, xử lý lỗi và khôi phục không làm sống lại dữ liệu/quyền đã xóa. | G03, G09 |
| M13 · Bình luận phẳng, phân trang, xóa và đếm | 33–34 | [ ] T13 · Chấp nhận 1–500 ký tự, từ chối 501. Chặn nhấn đúp, mất phản hồi thì tải lại và không tự gửi lại POST. Thử trùng thời điểm và xóa đồng thời. | G06 |
| Hạ tầng · CI, khóa ký và phân phối APK | 2–3, 11, 43, 48, 56 | [ ] T14 · Build sạch và có cache trên cloud, cô lập secret, kiểm phiên bản, checksum, chứng thư, cài đè, OAuth và chi phí thực. | G02, G10 |

## Điều kiện quyết định

- [ ] G01 · 11/30/44 — Giờ đã đo và dự toán còn lại kể cả dự phòng vừa quỹ đã chốt.
- [ ] G02 · 1–3/11/48/60 — Tài khoản, API và build thật hoạt động 0 VNĐ, không thẻ, không bật thanh toán. Kiểm đúng bản vá Go trên Render.
- [ ] G03 · 6/11/13–15/45/58 — T01, T10, T12 xác nhận biên quyền trước dữ liệu thật và lời mời.
- [ ] G04 · 7–11/17–20/29/45/47 — T03, T10 và đo hai upload cùng API/lexical, sau đó thêm feed. Ghi RSS, MemStats, goroutine, độ trễ lập lịch, HTTP và timeout.
- [ ] G05 · 10–11/16/44/53–54/60 — Tải nhiều tuần vừa hạn mức, thử cảnh báo, dừng, mở lại và hết hạn quyền truy cập mạng.
- [ ] G06 · 12/31–43/45/58 — T04–T07, T09, T10, T13 đúng hợp đồng DB/API cả khi có tranh chấp.
- [ ] G07 · 10/21/25–28/30/40/58 — T08 chỉ dùng `lexical-fnv1a-v1-768`, đúng dữ liệu mẫu, điểm và cách xử lý khi thiếu vector.
- [ ] G08 · 24/29–30/46–47/56/58 — T02, T03, T11 cùng vòng đời, đổi tài khoản, trợ năng, hiệu năng và tương thích trên máy thật theo §10.4.
- [ ] G09 · 11/42–44/51–54/60 — Đủ quyền nội dung, thông báo, đầu mối, trực hằng ngày, xóa khi không có truy cập và phục hồi đầy đủ Auth–DB–media. Thiếu bằng chứng hoặc phải loại bỏ dữ liệu vẫn chưa đạt.
- [ ] G10 · 3/11/48/56/58–60 — T14 trên APK ký ổn định, tắt debug, pin toolchain và phụ thuộc. Có quyết định về rủi ro hỗ trợ Go 1.24.x và jwx/v2 trước phát hành.
