-- Init script for PostgreSQL (chạy khi container khởi động lần đầu)

-- Tạo extension nếu cần
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Insert sample data (optional)
-- Lưu ý: GORM sẽ tự động tạo bảng, nên không cần CREATE TABLE ở đây

-- Sample users (sẽ được thêm sau khi bảng được tạo bởi GORM)
-- INSERT INTO users (name, email, password, created_at, updated_at) VALUES
-- ('John Doe', 'john@example.com', 'password123', NOW(), NOW()),
-- ('Jane Smith', 'jane@example.com', 'password456', NOW(), NOW());

-- Sample posts
-- INSERT INTO posts (title, content, user_id, created_at, updated_at) VALUES
-- ('First Post', 'This is my first blog post content...', 1, NOW(), NOW()),
-- ('Second Post', 'This is my second blog post content...', 1, NOW(), NOW()),
-- ('Jane''s Post', 'This is Jane''s first post...', 2, NOW(), NOW());