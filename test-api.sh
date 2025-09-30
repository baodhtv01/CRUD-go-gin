#!/bin/bash

# API Test Script for CRUD Go Gin
# Usage: ./test-api.sh

BASE_URL="http://localhost:8080"

echo "🚀 Testing CRUD Go Gin API"
echo "================================"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to make HTTP requests and show results
make_request() {
    local method=$1
    local endpoint=$2
    local data=$3
    local description=$4
    
    echo -e "\n${YELLOW}$description${NC}"
    echo "curl -X $method $BASE_URL$endpoint"
    
    if [ -n "$data" ]; then
        response=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X $method "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -d "$data")
    else
        response=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X $method "$BASE_URL$endpoint")
    fi
    
    # Extract HTTP code and body
    http_code=$(echo "$response" | grep "HTTP_CODE:" | cut -d: -f2)
    body=$(echo "$response" | sed '/HTTP_CODE:/d')
    
    # Color code based on HTTP status
    if [[ $http_code -ge 200 && $http_code -lt 300 ]]; then
        echo -e "${GREEN}✅ HTTP $http_code${NC}"
    else
        echo -e "${RED}❌ HTTP $http_code${NC}"
    fi
    
    # Pretty print JSON response
    echo "$body" | python3 -m json.tool 2>/dev/null || echo "$body"
    echo "--------------------------------"
}

# Wait for server to be ready
echo "⏳ Checking if server is running..."
if ! curl -s "$BASE_URL/health" > /dev/null; then
    echo -e "${RED}❌ Server is not running at $BASE_URL${NC}"
    echo "Please start the server first:"
    echo "  - Local: go run main.go"
    echo "  - Docker: docker-compose up"
    exit 1
fi
echo -e "${GREEN}✅ Server is running${NC}"

# Test Health Check
make_request "GET" "/health" "" "1. Health Check"

# Test User CRUD
echo -e "\n${YELLOW}👤 TESTING USER CRUD${NC}"
echo "================================"

# Create User 1
make_request "POST" "/api/users" '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
}' "2. Create User 1 (John)"

# Create User 2
make_request "POST" "/api/users" '{
    "name": "Jane Smith", 
    "email": "jane@example.com",
    "password": "password456"
}' "3. Create User 2 (Jane)"

# Get All Users
make_request "GET" "/api/users?page=1&limit=10" "" "4. Get All Users"

# Get User by ID
make_request "GET" "/api/users/1" "" "5. Get User by ID (1)"

# Update User
make_request "PUT" "/api/users/1" '{
    "name": "John Doe Updated",
    "email": "john.updated@example.com"
}' "6. Update User 1"

# Test Post CRUD
echo -e "\n${YELLOW}📝 TESTING POST CRUD${NC}"
echo "================================"

# Create Post 1
make_request "POST" "/api/posts" '{
    "title": "My First Blog Post",
    "content": "This is the content of my first blog post. It contains some interesting information about Go programming.",
    "user_id": 1
}' "7. Create Post 1 (by User 1)"

# Create Post 2
make_request "POST" "/api/posts" '{
    "title": "Learning Gin Framework",
    "content": "Today I learned about Gin framework for building REST APIs in Go. It is really powerful and easy to use.",
    "user_id": 1
}' "8. Create Post 2 (by User 1)"

# Create Post 3
make_request "POST" "/api/posts" '{
    "title": "Jane'\''s First Post",
    "content": "This is my first post on this platform. Looking forward to sharing more content!",
    "user_id": 2
}' "9. Create Post 3 (by User 2)"

# Get All Posts
make_request "GET" "/api/posts?page=1&limit=10" "" "10. Get All Posts"

# Get Post by ID
make_request "GET" "/api/posts/1" "" "11. Get Post by ID (1)"

# Update Post
make_request "PUT" "/api/posts/1" '{
    "title": "My First Blog Post - Updated",
    "content": "This is the updated content of my first blog post with more detailed information."
}' "12. Update Post 1"

# Get Posts by User
make_request "GET" "/api/users/1/posts?page=1&limit=10" "" "13. Get Posts by User 1"

# Error Testing
echo -e "\n${YELLOW}❌ TESTING ERROR CASES${NC}"
echo "================================"

# Test non-existent user
make_request "GET" "/api/users/999" "" "14. Get Non-existent User"

# Test non-existent post
make_request "GET" "/api/posts/999" "" "15. Get Non-existent Post"

# Test invalid user creation (duplicate email)
make_request "POST" "/api/users" '{
    "name": "Duplicate Email User",
    "email": "john@example.com",
    "password": "password789"
}' "16. Create User with Duplicate Email"

# Test invalid post creation (non-existent user)
make_request "POST" "/api/posts" '{
    "title": "Post with Invalid User",
    "content": "This post should fail because user does not exist.",
    "user_id": 999
}' "17. Create Post with Non-existent User"

# Cleanup (Delete)
echo -e "\n${YELLOW}🗑️  TESTING DELETE OPERATIONS${NC}"
echo "================================"

# Delete Post
make_request "DELETE" "/api/posts/3" "" "18. Delete Post 3"

# Delete User
make_request "DELETE" "/api/users/2" "" "19. Delete User 2"

# Verify deletion
make_request "GET" "/api/posts/3" "" "20. Verify Post 3 is Deleted"
make_request "GET" "/api/users/2" "" "21. Verify User 2 is Deleted"

echo -e "\n${GREEN}🎉 API Testing Completed!${NC}"
echo "================================"
echo -e "${YELLOW}💡 Additional Resources:${NC}"
echo "• Swagger UI: $BASE_URL/swagger/index.html"
echo "• Health Check: $BASE_URL/health"
echo "• API Base: $BASE_URL/api"