# Changelog

## Bài 8 — nghiệm thu bằng bộ Hurl chính thức của RealWorld

Lần chạy đầu trên DB trống: 8/13 file fail. Sau khi sửa: 13/13, chạy lại không reset DB vẫn pass.

### Sửa lỗi

| Endpoint | Lỗi | Sửa |
|---|---|---|
| `GET /articles`, `GET /articles/feed` | phần tử danh sách có `body` | danh sách trả `ArticleSummary` không có `body` |
| `GET/PUT/DELETE /articles/:slug`, favorite, comments | 404/403 dùng key `body` | key theo tài nguyên: `article`, `comment` |
| `GET /profiles/:username`, follow, unfollow | 404 dùng key `body` | key `profile` |
| `POST /articles`, `PUT /articles/:slug` | title trùng trả 409 | được phép; slug thêm hậu tố ngẫu nhiên |
| `PUT /articles/:slug` | `tagList` bị bỏ qua | thay toàn bộ tag; `[]` gỡ hết; `null` trả 422; không gửi thì giữ |

### Lỗi phát hiện thêm khi rà soát (bộ Hurl không kiểm)

- `POST /articles` với title `Feed` sinh slug `feed`, trùng route `/articles/feed`: nay là `feed-article`.
- `tagList` trả theo thứ tự tag được tạo, không theo thứ tự client gửi: lưu thêm `articles.tag_order`.
- Thiếu index `article_tags(tag_id)`.

### Thêm

- Swagger UI tại `/swagger/index.html`.
- `Dockerfile`, `docker-compose.yml` (healthcheck), workflow GitHub Actions.
- pprof trên cổng nội bộ (`PPROF_ADDR`).

## Bài 4

- `PUT /user`, `PUT /articles/:slug` chấp nhận chuỗi rỗng cho `username`/`title` (có từ bài 2): thêm validator `notblank`.
