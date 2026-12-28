# Stage build: có toàn bộ toolchain Go, không nằm trong image cuối.
FROM golang:1.27 AS build
WORKDIR /src
# Chép go.mod trước để lớp tải dependency được cache khi chỉ sửa mã nguồn.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# CGO_ENABLED=0: binary tĩnh, chạy được trên image không có libc.
# noswagger: bỏ Swagger UI nhúng để image nhỏ; xem internal/router.
RUN CGO_ENABLED=0 go build -tags noswagger -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Stage chạy: chỉ có binary (file migration đã được embed bên trong).
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]
