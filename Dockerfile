# 1-bosqich: binar faylni yig'ish.
# Paketlar repodagi vendor/ papkasida, shuning uchun internetdan hech narsa yuklanmaydi.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -mod=vendor -ldflags="-s -w" -o /out/main ./cmd/main.go

# 2-bosqich: faqat binar fayl.
# ca-certificates - Telegram'ga HTTPS so'rovlar (xatoliklar guruhi) uchun.
# Sozlamalar (.env) va uploads/ image'ga kirmaydi, ular docker-compose.yml orqali mount qilinadi.
# Qaysi foydalanuvchi nomidan ishlashi ham docker-compose.yml da (user:).
FROM alpine:3.22
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/main /app/main
CMD ["/app/main"]
