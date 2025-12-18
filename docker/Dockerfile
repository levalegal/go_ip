# Multi-stage build
# Stage 1: Build
FROM golang:1.21-alpine AS builder

# Установка необходимых инструментов
RUN apk add --no-cache git make protobuf protobuf-dev

# Установка protoc plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest && \
    go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest

WORKDIR /app

# Копирование go mod файлов
COPY go.mod go.sum ./
RUN go mod download

# Копирование исходного кода
COPY . .

# Генерация proto файлов
RUN make proto || true

# Сборка приложения
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server ./cmd/server

# Stage 2: Runtime
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Копирование бинарника
COPY --from=builder /app/bin/server .

# Создание директории для БД
RUN mkdir -p /data

# Volumes для конфигурации и БД
VOLUME ["/data"]

EXPOSE 8080 9090

CMD ["./server"]

