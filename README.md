# Conduit — backend RealWorld bằng Go, Echo v5, GORM

Bài tập học phần "Echo Framework – Xây dựng REST API với Go".

## Chạy

```sh
docker run -d --name conduit-db -e POSTGRES_USER=conduit -e POSTGRES_PASSWORD=secret \
  -e POSTGRES_DB=conduit -p 5434:5432 postgres:16
cp .env.example .env       # điền JWT_SECRET: openssl rand -base64 48
set -a; . ./.env; set +a
go run ./cmd/api
```

Cổng mặc định là 8080, đổi bằng biến `PORT`.

## Cấu trúc

```
cmd/api/            khởi động: config, DB, router, graceful shutdown
cmd/seed/           sinh dữ liệu mẫu (3 user, 50 bài, jake follow jane)
internal/config/    đọc biến môi trường
internal/models/    struct GORM
internal/repository/ truy vấn DB, không biết gì về HTTP
internal/presenter/ DTO và mapper theo format RealWorld
internal/handlers/  nhận request, trả JSON
internal/middleware/ JWT bắt buộc / tùy chọn, chủ sở hữu bài viết
internal/service/   bcrypt, ký JWT
internal/router/    middleware và route
migrations/         SQL của golang-migrate (users, tags)
```

## Bind an toàn (bài 2)

| | Trước | Sau |
|---|---|---|
| Định danh bài viết | DTO có `slug` (`param` + `json`), `c.Bind` cho body ghi đè path | chỉ `c.Param("slug")` |
| Field trong DTO | có `id` | chỉ `title`, `description`, `body` |
| `PUT /api/articles/a` với `slug:"b"` | bài **b** bị sửa | chỉ bài **a** bị sửa |

## Thử nhanh

```sh
go run ./cmd/seed     # user jake, jane (mật khẩu password123), 3 bài, tag, comment
go run ./cmd/api
curl -s localhost:8080/api/articles/seed-2          # author jane, tagList ["go","gorm","docker"]

TOKEN=$(curl -s -X POST localhost:8080/api/users/login -H 'Content-Type: application/json' \
  -d '{"user":{"email":"jane@example.com","password":"password123"}}' | jq -r .user.token)
curl -s localhost:8080/api/user -H "Authorization: Token $TOKEN"
# {"user":{"email":"jane@example.com","token":"...","username":"jane","bio":null,"image":null}}
curl -s localhost:8080/api/user                     # 401 {"errors":{"token":["is missing"]}}
```

## N+1: GET /api/articles với 20 bài (bài 3)

Đếm câu SQL bằng `DB_LOG_SQL=true`; thời gian là trung vị 200 request khi tắt log SQL.

| Cách nạp tác giả (tag luôn `Preload`, tốn 2 câu) | Tổng SQL | SELECT users | Trung vị |
|---|---|---|---|
| Vòng lặp, mỗi bài một câu (N+1) | 23 | 20 | 11.79 ms |
| `Preload("Author")` | 4 | 1 | 4.08 ms |
| `Joins("Author")` (đang dùng) | 3 | 0 | 3.49 ms |

## Lọc, phân trang, feed (bài 5)

`GET /api/articles?tag=&author=&limit=&offset=` (limit mặc định 20, tối đa 100) và
`GET /api/articles/feed` (cần token). Trên 50 bài seed: `?limit=20&offset=40` trả 10 bài,
`articlesCount: 50`; feed của jake có 17 bài, toàn của jane.

Mở rộng ngoài đặc tả: `?cursor=` (trang đầu) hoặc `?cursor=<nextCursor>` phân trang theo khóa.
`EXPLAIN ANALYZE` trên 200.050 bài, lấy trang ở vị trí 150.000:

| | OFFSET | Keyset |
|---|---|---|
| Không index `(created_at, id)` | 85.7 ms | 22.9 ms |
| Có index | 29.8 ms | 0.08 ms |

Login giới hạn 5 lần/phút mỗi IP (`LOGIN_RATE_PER_MINUTE`, 0 để tắt); lần thứ 6 trả 429.

## Favorite, follow, xóa comment (bài 6)

```sh
curl -s -X POST localhost:8080/api/articles/seed-2/favorite -H "Authorization: Token $TOKEN"
# "favorited":true,"favoritesCount":1 — gọi lại nhiều lần vẫn vậy
curl -s -X POST localhost:8080/api/profiles/jake/follow -H "Authorization: Token $TOKEN"
# {"profile":{"username":"jake",...,"following":true}}
```

- `GET /api/articles?favorited=<username>` lọc bài người đó đã thích.
- Một trang 20 bài cho người đã đăng nhập: 64 câu SELECT khi tính từng bài, còn 6 câu khi gom nhóm.
- `articles.favorites_count` cập nhật trong transaction; 50 user thích song song cho đúng 50.

## Kiểm tra trước khi commit

```sh
gofmt -l .
go vet ./...
go test ./...
go-race test -race ./...   # go-race: dùng gcc trên máy, không có thì chạy trong image golang
```
