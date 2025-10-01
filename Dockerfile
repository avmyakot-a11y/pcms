# Multi-stage build для Go приложения

# Этап сборки
FROM golang:1.21-alpine AS builder

# Установка зависимостей для сборки (если нужны)
RUN apk add --no-cache git

# Установка рабочей директории
WORKDIR /app

# Копирование go.mod и go.sum для загрузки зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копирование исходного кода
COPY . .

# Сборка приложения
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o pcm-zabbix cmd/main.go

# Финальный этап
FROM alpine:latest

# Установка ca-certificates для HTTPS запросов
RUN apk --no-cache add ca-certificates

# Создание непривилегированного пользователя
RUN adduser -D -s /bin/sh appuser

# Установка рабочей директории
WORKDIR /app

# Копирование бинарного файла из builder образа
COPY --from=builder /app/pcm-zabbix .

# Копирование конфигурационных файлов
COPY --from=builder /app/configs ./configs

# Копирование шаблонов
COPY --from=builder /app/templates ./templates

# Изменение владельца файлов
RUN chown -R appuser:appuser /app

# Переключение на непривилегированного пользователя
USER appuser

# Порт для возможного веб-интерфейса (если будет добавлен)
EXPOSE 8080

# Команда запуска приложения
ENTRYPOINT ["./pcm-zabbix"]