# Conduit — backend RealWorld bằng Go, Echo v5, GORM

Bài tập học phần "Echo Framework – Xây dựng REST API với Go".

Đủ 19 endpoint của đặc tả RealWorld, qua bộ test Hurl chính thức.

## Chạy

Cả hệ thống bằng Docker Compose (API ở cổng 18091):

```sh
JWT_SECRET=$(openssl rand -base64 48) docker compose up -d --build --wait
curl -s localhost:18091/api/ping      # {"message":"pong"}
docker compose down
```

Khi phát triển:

```sh
docker run -d --name conduit-db -e POSTGRES_USER=conduit -e POSTGRES_PASSWORD=secret \
  -e POSTGRES_DB=conduit -p 5434:5432 postgres:16
docker run -d --name conduit-redis -p 6380:6379 redis:7
cp .env.example .env       # điền JWT_SECRET: openssl rand -base64 48
go run ./cmd/seed          # tùy chọn: user jake, jane, alex (mật khẩu password123); -articles=10000
go run ./cmd/api           # tự nạp .env; biến đã export được ưu tiên
```

Cổng mặc định 8080, đổi bằng `PORT`. Tài liệu API: `http://localhost:8080/swagger/index.html`
(nút Authorize nhập `Token <jwt>`). Image Docker build với `-tags noswagger` nên không có Swagger UI.

## Cấu trúc

```
cmd/api/             khởi động: config, DB, Redis, router, pprof, healthcheck
cmd/seed/            sinh dữ liệu mẫu
internal/config/     đọc biến môi trường (.env)
internal/models/     struct GORM
internal/repository/ truy vấn DB, không biết gì về HTTP
internal/presenter/  DTO và mapper theo format RealWorld
internal/handlers/   nhận request, trả JSON
internal/middleware/ JWT bắt buộc / tùy chọn, chủ sở hữu bài viết
internal/service/    bcrypt, JWT, cache tag (Redis)
internal/router/     middleware, route, Swagger
migrations/          SQL của golang-migrate (users, tags); bảng còn lại do AutoMigrate
docs/                Swagger do swag sinh
```

## Ngoài đặc tả

- `?cursor=` (trang đầu) / `?cursor=<nextCursor>`: phân trang theo khóa.
- Login giới hạn 5 lần/phút mỗi IP (`LOGIN_RATE_PER_MINUTE`, 0 để tắt).
- `GET /api/tags` cache Redis 10 phút, xóa khi tạo/sửa bài; Redis tắt vẫn trả 200.
- `PPROF_ADDR=localhost:6060`: pprof trên cổng nội bộ.

## Kiểm tra

```sh
gofmt -l .                 # không in gì
go vet ./...
go test ./...              # ok; TestIntegration... cần Docker, không có thì SKIP
go test ./... -race        # cần gcc; không có gcc dùng go-race (nhóm integration bị SKIP)
swag init -g cmd/api/main.go -o docs     # sau khi đổi annotation hoặc DTO
```

Bộ test chính thức ([gothinkster/realworld](https://github.com/gothinkster/realworld), cần
[hurl](https://hurl.dev)); server phải chạy với `LOGIN_RATE_PER_MINUTE=0`:

```sh
HOST=http://localhost:18091 ./specs/api/run-api-tests-hurl.sh   # trong repo realworld
# Executed files: 13  Executed requests: 157  Succeeded files: 13 (100.0%)
```

## Chống ghi đè khi bind (bài 2)

`PUT /api/articles/a` với body có `slug` và `id` của bài khác. "Trước" là bản lỗi viết tạm để so sánh.

| | Trước: DTO có `slug` (`param` + `json`) và `id`, dùng `c.Bind` | Sau (code hiện tại) |
|---|---|---|
| Body có `"slug":"b"` | path bị ghi đè, bài **b** bị sửa | chỉ bài **a** được sửa |
| Body có `"id":999` | sinh thêm một bản ghi id 999 | bị bỏ qua |
| Cách làm | | DTO chỉ có field được phép sửa, định danh lấy từ path, đọc bằng `echo.BindBody` |

## N+1: GET /api/articles với 20 bài (bài 3)

Đo ở bài 3, khách chưa đăng nhập. Đếm câu SQL bằng `DB_LOG_SQL=true`; thời gian phản hồi là trung
vị 200 request khi tắt log SQL. Tag luôn nạp bằng `Preload` (2 câu) ở cả ba cách.

| Cách nạp tác giả | Số câu SQL | Trong đó SELECT users | Thời gian phản hồi |
|---|---|---|---|
| Trước khi sửa: mỗi bài một câu (N+1) | 23 | 20 | 11.79 ms |
| `Preload("Author")` | 4 | 1 | 4.08 ms |
| `Joins("Author")` (đang dùng) | 3 | 0 | 3.49 ms |

## Số đo khác

| | Trước | Sau |
|---|---|---|
| Số câu SQL, `GET /articles` 5 → 50 bài (đã đăng nhập) | | 5, không đổi |
| `comments WHERE article_id` (100k dòng), thêm index | 6.0 ms | 0.09 ms |
| `favorites WHERE article_id` (40k dòng), thêm index | 3.0 ms | 0.04 ms |
| Keyset so với OFFSET, vị trí 150.000 (bài 5) | 29.8 ms | 0.08 ms |

Tải `GET /api/articles` (10.000 bài, `hey` 30 giây, 50 kết nối), trước và sau khi thay
`Preload("Tags")` (khoảng 26% CPU theo pprof) bằng một câu JOIN. Hai đợt đo, mỗi đợt chạy xen
kẽ hai lần, trên máy còn việc khác đang chạy:

| | req/s | p50 | p99 |
|---|---|---|---|
| Đợt 1, trước | 2.637 – 2.754 | 17.4 – 18.1 ms | 34.4 – 36.0 ms |
| Đợt 1, sau | 3.184 – 3.345 | 14.3 – 15.0 ms | 29.3 – 30.5 ms |
| Đợt 2, trước | 2.439 – 2.623 | 18.1 – 18.8 ms | 38.9 – 50.4 ms |
| Đợt 2, sau | 2.810 – 2.995 | 15.5 – 16.2 ms | 40.2 – 49.7 ms |

Throughput tăng và p50 giảm ở cả hai đợt (khoảng 14–21%). p99 chỉ giảm ở đợt 1, đợt 2 gần như
không đổi, nên chưa kết luận được về p99.

