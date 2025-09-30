#!/bin/bash

# CRUD Go Gin Project Management Script
# Usage: ./manage.sh [command]

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m' 
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

show_help() {
    echo -e "${BLUE}🚀 CRUD Go Gin Project Management${NC}"
    echo "=================================="
    echo "Available commands:"
    echo ""
    echo -e "${GREEN}Development:${NC}"
    echo "  start         - Start the project with Docker Compose"
    echo "  stop          - Stop all containers"
    echo "  restart       - Restart the project"
    echo "  logs          - Show application logs"
    echo "  status        - Show container status"
    echo ""
    echo -e "${GREEN}Testing:${NC}"
    echo "  test          - Run API tests"
    echo "  health        - Check API health"
    echo ""
    echo -e "${GREEN}Database:${NC}"
    echo "  db-logs       - Show database logs"
    echo "  db-shell      - Connect to PostgreSQL shell"
    echo ""
    echo -e "${GREEN}Development Tools:${NC}"
    echo "  build         - Build Go application locally"
    echo "  run-local     - Run application locally (requires PostgreSQL)"
    echo "  swagger       - Generate Swagger documentation"
    echo "  clean         - Clean Docker resources"
    echo ""
    echo -e "${GREEN}Information:${NC}"
    echo "  urls          - Show important URLs"
    echo "  help          - Show this help message"
}

show_urls() {
    echo -e "${BLUE}📋 Important URLs${NC}"
    echo "=================================="
    echo -e "API Base:        ${GREEN}http://localhost:8080/api${NC}"
    echo -e "Health Check:    ${GREEN}http://localhost:8080/health${NC}"
    echo -e "Swagger UI:      ${GREEN}http://localhost:8080/swagger/index.html${NC}"
    echo -e "PostgreSQL:      ${GREEN}localhost:5432${NC}"
    echo ""
    echo -e "${YELLOW}Database Credentials:${NC}"
    echo "  Host:     localhost"
    echo "  Port:     5432"
    echo "  Database: crud_demo"
    echo "  Username: postgres"
    echo "  Password: password"
}

start_project() {
    echo -e "${BLUE}🚀 Starting CRUD Go Gin project...${NC}"
    docker-compose up --build -d
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ Project started successfully!${NC}"
        echo ""
        show_urls
    else
        echo -e "${RED}❌ Failed to start project${NC}"
        exit 1
    fi
}

stop_project() {
    echo -e "${YELLOW}🛑 Stopping project...${NC}"
    docker-compose down
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ Project stopped successfully!${NC}"
    else
        echo -e "${RED}❌ Failed to stop project${NC}"
        exit 1
    fi
}

restart_project() {
    echo -e "${YELLOW}🔄 Restarting project...${NC}"
    stop_project
    echo ""
    start_project
}

show_logs() {
    echo -e "${BLUE}📋 Application Logs${NC}"
    echo "Press Ctrl+C to exit"
    echo "=================================="
    docker-compose logs -f go_api
}

show_status() {
    echo -e "${BLUE}📊 Container Status${NC}"
    echo "=================================="
    docker-compose ps
}

test_api() {
    echo -e "${BLUE}🧪 Running API Tests${NC}"
    echo "=================================="
    if [ ! -f "./test-api.sh" ]; then
        echo -e "${RED}❌ test-api.sh not found${NC}"
        exit 1
    fi
    ./test-api.sh
}

check_health() {
    echo -e "${BLUE}🏥 Health Check${NC}"
    echo "=================================="
    response=$(curl -s http://localhost:8080/health)
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ API is healthy${NC}"
        echo "$response" | python3 -m json.tool 2>/dev/null || echo "$response"
    else
        echo -e "${RED}❌ API is not responding${NC}"
        echo "Make sure the project is running: ./manage.sh start"
    fi
}

db_logs() {
    echo -e "${BLUE}📋 Database Logs${NC}"
    echo "Press Ctrl+C to exit"
    echo "=================================="
    docker-compose logs -f postgres_db
}

db_shell() {
    echo -e "${BLUE}🗄️  Connecting to PostgreSQL...${NC}"
    echo "=================================="
    docker-compose exec postgres_db psql -U postgres -d crud_demo
}

build_local() {
    echo -e "${BLUE}🔨 Building Go application...${NC}"
    go build -o main .
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ Build successful!${NC}"
        echo "Binary created: ./main"
    else
        echo -e "${RED}❌ Build failed${NC}"
        exit 1
    fi
}

run_local() {
    echo -e "${BLUE}🏃 Running application locally...${NC}"
    echo -e "${YELLOW}Note: Make sure PostgreSQL is running on localhost:5432${NC}"
    echo "=================================="
    
    if [ ! -f "./main" ]; then
        echo "Building application first..."
        build_local
    fi
    
    ./main
}

generate_swagger() {
    echo -e "${BLUE}📚 Generating Swagger documentation...${NC}"
    
    if ! command -v swag &> /dev/null; then
        echo "Installing swag..."
        go install github.com/swaggo/swag/cmd/swag@latest
    fi
    
    swag init
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ Swagger documentation generated!${NC}"
    else
        echo -e "${RED}❌ Failed to generate Swagger documentation${NC}"
        exit 1
    fi
}

clean_docker() {
    echo -e "${YELLOW}🧹 Cleaning Docker resources...${NC}"
    echo "This will remove containers, networks, and volumes"
    read -p "Are you sure? (y/N): " -n 1 -r
    echo
    
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        docker-compose down -v --rmi all --remove-orphans
        echo -e "${GREEN}✅ Docker resources cleaned!${NC}"
    else
        echo "Cancelled."
    fi
}

# Main command handler
case "${1:-help}" in
    "start")
        start_project
        ;;
    "stop")
        stop_project
        ;;
    "restart")
        restart_project
        ;;
    "logs")
        show_logs
        ;;
    "status")
        show_status
        ;;
    "test")
        test_api
        ;;
    "health")
        check_health
        ;;
    "db-logs")
        db_logs
        ;;
    "db-shell")
        db_shell
        ;;
    "build")
        build_local
        ;;
    "run-local")
        run_local
        ;;
    "swagger")
        generate_swagger
        ;;
    "clean")
        clean_docker
        ;;
    "urls")
        show_urls
        ;;
    "help"|*)
        show_help
        ;;
esac