# Сборка
FROM golang:1.25.0 AS builder

WORKDIR /app

# Кэширование зависимостей и исходного кода
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Сборка статического бинарника для Linux'a
RUN CGO_ENABLED=0 GOOS=linux go build -o app

FROM alpine:latest
WORKDIR /app

# Блок копирования созданного бинарника и поддиректории `web`
COPY --from=builder /app/app .
COPY --from=builder /app/web ./web

# Открытие порта 
EXPOSE 7540

# Определение переменных окружения
ENV TODO_PORT=7540
ENV TODO_DBFILE=/app/scheduler.db

# Ключ на старт. Запуск. Поехали!
CMD ["./app"]