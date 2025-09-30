# CRUD Go Gin Demo Project

Đây là một project demo CRUD hoàn chỉnh được xây dựng bằng **Go** và **Gin framework**, kết hợp với **PostgreSQL** và **GORM**. Project được thiết kế theo mô hình **Clean Architecture** với đầy đủ tính năng CRUD cho User và Post entities.

## 🚀 Tính năng

- ✅ **CRUD hoàn chỉnh** cho User và Post
- ✅ **Clean Architecture** (Controllers, Services, Models)
- ✅ **PostgreSQL** với GORM ORM
- ✅ **Auto Migration** khi khởi động
- ✅ **Swagger Documentation** tích hợp
- ✅ **Docker & Docker Compose** support
- ✅ **Pagination** cho list APIs
- ✅ **Environment Configuration** với .env
- ✅ **CORS** middleware
- ✅ **Error handling** chi tiết

## 📁 Cấu trúc Project

```
CRUD-go-gin/
├── config/
│   └── database.go          # Cấu hình database
├── controllers/
│   ├── user_controller.go   # User controller
│   └── post_controller.go   # Post controller
├── models/
│   ├── user.go             # User model & DTOs
│   └── post.go             # Post model & DTOs
├── services/
│   ├── user_service.go     # User business logic
│   └── post_service.go     # Post business logic
├── routes/
│   └── routes.go           # Route definitions
├── docs/
│   └── docs.go             # Swagger documentation
├── main.go                 # Entry point
├── go.mod                  # Go modules
├── .env                    # Environment variables
├── Dockerfile              # Docker build file
├── docker-compose.yml      # Docker compose configuration
└── README.md              # Documentation
```

## 🛠️ Công nghệ sử dụng

- **Go 1.23**
- **Gin Web Framework**
- **GORM** (Go ORM)
- **PostgreSQL**
- **Swagger/OpenAPI 3.0**
- **Docker & Docker Compose**

## 🎛️ Management Script

Project cung cấp script `manage.sh` để quản lý dễ dàng:

### Development Commands
```bash
./manage.sh start      # Khởi động project với Docker
./manage.sh stop       # Dừng tất cả containers
./manage.sh restart    # Khởi động lại project
./manage.sh logs       # Xem logs ứng dụng
./manage.sh status     # Kiểm tra trạng thái containers
```

### Testing Commands
```bash
./manage.sh test       # Chạy test API hoàn chỉnh
./manage.sh health     # Kiểm tra health API
```

### Database Commands
```bash
./manage.sh db-logs    # Xem logs database
./manage.sh db-shell   # Kết nối PostgreSQL shell
```

### Development Tools
```bash
./manage.sh build      # Build ứng dụng Go locally
./manage.sh run-local  # Chạy ứng dụng local (cần PostgreSQL)
./manage.sh swagger    # Generate Swagger docs
./manage.sh clean      # Xóa Docker resources
```

### Information
```bash
./manage.sh urls       # Hiển thị các URLs quan trọng
./manage.sh help       # Hiển thị trợ giúp
```

## 📊 Database Schema

### Users Table
```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR NOT NULL,
    email VARCHAR UNIQUE NOT NULL,
    password VARCHAR NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
```

### Posts Table
```sql
CREATE TABLE posts (
    id SERIAL PRIMARY KEY,
    title VARCHAR NOT NULL,
    content TEXT NOT NULL,
    user_id INTEGER REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
```

## 🔗 API Endpoints

### User APIs
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/users` | Lấy danh sách users (có pagination) |
| GET | `/api/users/{id}` | Lấy user theo ID |
| POST | `/api/users` | Tạo user mới |
| PUT | `/api/users/{id}` | Cập nhật user |
| DELETE | `/api/users/{id}` | Xóa user |
| GET | `/api/users/{user_id}/posts` | Lấy posts của user từ |

### Post APIs
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/posts` | Lấy danh sách posts (có pagination) |
| GET | `/api/posts/{id}` | Lấy post theo ID |
| POST | `/api/posts` | Tạo post mới |
| PUT | `/api/posts/{id}` | Cập nhật post |
| DELETE | `/api/posts/{id}` | Xóa post |

### Other APIs
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/swagger/*` | Swagger UI documentation |

## 🚀 Cách chạy Project

### Phương pháp 0: Sử dụng Management Script (Recommended)

Project cung cấp script quản lý tiện lợi để dễ dàng thao tác:

```bash
# Hiển thị trợ giúp
./manage.sh help

# Khởi động project
./manage.sh start

# Kiểm tra trạng thái
./manage.sh status

# Test API
./manage.sh test

# Kiểm tra health
./manage.sh health

# Xem logs
./manage.sh logs

# Dừng project
./manage.sh stop
```

### Phương pháp 1: Chạy trực tiếp (Local Development)

#### Prerequisites
- Go 1.21 trở lên
- PostgreSQL đã cài đặt và đang chạy

#### Bước 1: Clone project
```bash
git clone <repository-url>
cd CRUD-go-gin
```

#### Bước 2: Cài đặt dependencies
```bash
go mod download
```

#### Bước 3: Cấu hình database
1. Tạo database PostgreSQL:
```sql
CREATE DATABASE crud_demo;
```

2. Cập nhật file `.env` với thông tin database của bạn:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=crud_demo
DB_SSLMODE=disable
PORT=8080
```

#### Bước 4: Chạy ứng dụng
```bash
go run main.go
```

Server sẽ chạy tại: `http://localhost:8080`

### Phương pháp 2: Chạy với Docker Compose (Recommended)

#### Prerequisites
- Docker và Docker Compose đã cài đặt

#### Bước 1: Clone project
```bash
git clone <repository-url>
cd CRUD-go-gin
```

#### Bước 2: Chạy với Docker Compose
```bash
# Build và chạy tất cả services
docker-compose up --build

# Hoặc chạy ở background
docker-compose up --build -d
```

#### Bước 3: Kiểm tra services
```bash
# Xem logs
docker-compose logs go_api
docker-compose logs postgres_db

# Xem status
docker-compose ps
```

#### Dừng services
```bash
docker-compose down

# Dừng và xóa volumes (data sẽ bị mất)
docker-compose down -v
```

## 📚 Sử dụng API

### 1. Kiểm tra Health
```bash
curl http://localhost:8080/health
```

### 2. Tạo User mới
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### 3. Lấy danh sách Users
```bash
curl http://localhost:8080/api/users?page=1&limit=10
```

### 4. Tạo Post mới
```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Post",
    "content": "This is the content of my first post...",
    "user_id": 1
  }'
```

### 5. Lấy danh sách Posts
```bash
curl http://localhost:8080/api/posts?page=1&limit=10
```

## 📖 Swagger Documentation

Sau khi chạy server, bạn có thể truy cập Swagger UI tại:
```
http://localhost:8080/swagger/index.html
```

Tại đây bạn có thể:
- Xem tất cả API endpoints
- Test API trực tiếp từ browser
- Xem schema của request/response

## 🔧 Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `password` |
| `DB_NAME` | Database name | `crud_demo` |
| `DB_SSLMODE` | SSL mode | `disable` |
| `PORT` | Server port | `8080` |
| `GIN_MODE` | Gin mode (debug/release) | `debug` |

## 🐛 Troubleshooting

### Lỗi kết nối Database
1. Kiểm tra PostgreSQL đã chạy chưa
2. Kiểm tra thông tin trong file `.env`
3. Đảm bảo database `crud_demo` đã được tạo

### Lỗi port đã được sử dụng
```bash
# Kiểm tra process đang sử dụng port 8080
lsof -i :8080

# Kill process nếu cần
kill -9 <PID>
```

### Docker issues
```bash
# Xóa tất cả containers và images
docker-compose down --rmi all -v --remove-orphans

# Rebuild từ đầu
docker-compose up --build --force-recreate
```

## 📝 Notes cho người mới học Go

### 1. Cấu trúc Project
- **models/**: Định nghĩa struct và database schema
- **services/**: Chứa business logic, xử lý data
- **controllers/**: Xử lý HTTP requests/responses
- **routes/**: Định nghĩa API endpoints

### 2. GORM Tips
- Auto migration tự động tạo/update bảng
- Soft delete: record không bị xóa hoàn toàn
- Preload: Load related data (như User khi query Post)

### 3. Gin Framework
- Middleware: Xử lý cross-cutting concerns (CORS, logging...)
- Context: Chứa request/response data
- JSON binding: Tự động parse JSON từ request body

### 4. Best Practices
- Luôn validate input data
- Handle errors properly
- Use environment variables cho config
- Implement pagination cho list APIs
- Use DTOs để control API response

## 🤝 Contributing

1. Fork the project
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

**Happy Coding! 🚀**