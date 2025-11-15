# Многоэтапная сборка для уменьшения размера образа
FROM golang:1.24-alpine AS builder

# Устанавливаем зависимости для сборки
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем go mod файлы
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=1 GOOS=linux \
    CGO_CFLAGS="-D_LARGEFILE64_SOURCE" \
    go build -a -installsuffix cgo -o photo_gallery .

# Финальный образ
FROM alpine:latest

# Устанавливаем необходимые библиотеки для SQLite и wget для healthcheck
RUN apk --no-cache add ca-certificates sqlite wget

WORKDIR /root/

# Копируем бинарник из builder
COPY --from=builder /app/photo_gallery .

# Создаем директории для загрузок и превью
RUN mkdir -p uploads previews

# Открываем порт
EXPOSE 8080

# Запускаем приложение
CMD ["./photo_gallery"]

