# Multi-stage build để tối ưu kích thước image

# Stage 1: Build stage
FROM golang:1.23-alpine AS builder

# Cài đặt git (cần thiết cho go mod download)
RUN apk add --no-cache git

# Thiết lập working directory
WORKDIR /app

# Copy go mod và go sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build ứng dụng
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Stage 2: Runtime stage
FROM alpine:latest

# Cài đặt ca-certificates cho HTTPS
RUN apk --no-cache add ca-certificates

# Tạo user không có quyền root để chạy ứng dụng
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

WORKDIR /root/

# Copy binary từ builder stage
COPY --from=builder /app/main .
COPY --from=builder /app/.env .

# Thay đổi ownership
RUN chown -R appuser:appgroup /root/

# Chuyển sang user không có quyền root
USER appuser

# Expose port
EXPOSE 8080

# Command để chạy ứng dụng
CMD ["./main"]