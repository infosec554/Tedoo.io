#!/bin/bash

echo "🚀 Initializing new project from template..."

# Ask for project details
read -p "Enter project name (e.g., my-service): " PROJECT_NAME
read -p "Enter module path (e.g., github.com/user/my-service): " MODULE_PATH
read -p "Enter database name (default: ${PROJECT_NAME}_db): " DB_NAME
DB_NAME=${DB_NAME:-${PROJECT_NAME}_db}

echo "📝 Updating project configuration..."

# Update go.mod
sed -i "s|module clean_architecture|module ${MODULE_PATH}|g" go.mod

# Update all import paths
find . -type f -name "*.go" -exec sed -i "s|clean_architecture|${MODULE_PATH}|g" {} +

# Update .env file
sed -i "s|APP_NAME=clean_arch_service|APP_NAME=${PROJECT_NAME}|g" .env
sed -i "s|DB_NAME=clean_arch|DB_NAME=${DB_NAME}|g" .env

# Update docker-compose.yaml
sed -i "s|clean_arch|${PROJECT_NAME}|g" docker-compose.yaml

# Update Makefile
sed -i "s|clean_arch|${PROJECT_NAME}|g" Makefile

# Run go mod tidy
go mod tidy

echo "✅ Project initialized successfully!"
echo "📦 Project Name: ${PROJECT_NAME}"
echo "📁 Module Path: ${MODULE_PATH}"
echo ""
echo "Next steps:"
echo "  1. Run 'make up' to start services"
echo "  2. Check http://localhost:8082/api/swagger for API docs"
echo "  3. Start building your business logic in domain/ and service/"
