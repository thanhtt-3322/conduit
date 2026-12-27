# Conduit — backend RealWorld bằng Go, Echo v5, GORM

Bài tập học phần "Echo Framework – Xây dựng REST API với Go".

## Chạy

```sh
docker run -d --name conduit-db -e POSTGRES_USER=conduit -e POSTGRES_PASSWORD=secret \
  -e POSTGRES_DB=conduit -p 5434:5432 postgres:16
cp .env.example .env
set -a; . ./.env; set +a
go run ./cmd/api
```

Cổng mặc định là 8080, đổi bằng biến `PORT`.

## Cấu trúc

```
cmd/api/            khởi động: config, DB, router, graceful shutdown
internal/config/    đọc biến môi trường
internal/models/    struct GORM
internal/repository/ truy vấn DB, không biết gì về HTTP
internal/handlers/  nhận request, trả JSON
internal/router/    middleware và route
migrations/         SQL của golang-migrate (users, tags)
```

## Kiểm tra trước khi commit

```sh
gofmt -l .
go vet ./...
go test ./...
go-race test -race ./...   # go-race: dùng gcc trên máy, không có thì chạy trong image golang
```
