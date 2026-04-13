# Go derleme imajı
FROM golang:1.22-alpine AS builder

# Çalışma dizinini ayarla
WORKDIR /app

# SQLite kütüphanesi C bağımlılıkları gerektirdiği için CGO'yu aç ve gerekli paketleri indir
ENV CGO_ENABLED=1
RUN apk add --no-cache gcc musl-dev

# Modül dosyalarını kopyala ve bağımlılıkları yükle
COPY go.mod go.sum ./
RUN go mod download

# Tüm kaynak kodları kopyala
COPY . .

# Uygulamayı derle (swagger doc ile birlikte)
RUN go build -o golearn-api .

# Küçültülmüş çalıştırma imajı (Alpine CGO uyumlu yapıda)
FROM alpine:latest
WORKDIR /app

# Derlenen çalıştırılabilir dosyayı kopyala
COPY --from=builder /app/golearn-api .

# API'nin yayınlandığı port
EXPOSE 8080

# Kapsayıcı ayağa kalktığında çalıştırılacak komut
CMD ["./golearn-api"]
