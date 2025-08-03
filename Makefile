# Kafka Microservices Makefile

.PHONY: help start stop build clean logs test restart status

# Default target
.DEFAULT_GOAL := help

## Display this help message
help:
	@echo "🚀 Kafka Microservices Management"
	@echo ""
	@echo "Available commands:"
	@echo "  make start     - Start all services (Kafka + Go services)"
	@echo "  make stop      - Stop all services"
	@echo "  make restart   - Restart all services"
	@echo "  make build     - Build Docker images for Go services"
	@echo "  make logs      - Show logs for all services"
	@echo "  make status    - Show status of all services"
	@echo "  make test      - Test the system by creating a user"
	@echo "  make clean     - Clean up Docker resources"
	@echo ""

## Start all services (one command to rule them all!)
start:
	@echo "🚀 Starting all services..."
	@docker-compose up -d --build
	@echo "✅ All services started!"
	@echo ""
	@echo "📋 Service URLs:"
	@echo "  • Web Server:    http://localhost:8080"
	@echo "  • Health Check:  http://localhost:8080/health"
	@echo "  • Kafka UI:      http://localhost:8090"
	@echo ""
	@echo "🧪 Test the system:"
	@echo "  make test"

## Stop all services
stop:
	@echo "🛑 Stopping all services..."
	@docker-compose down
	@echo "✅ All services stopped!"

## Restart all services
restart: stop start

## Build Docker images for Go services
build:
	@echo "🔨 Building Docker images..."
	@docker-compose build --no-cache
	@echo "✅ Build complete!"

## Show logs for all services
logs:
	@docker-compose logs -f

## Show logs for a specific service (usage: make logs-service SERVICE=webserver)
logs-service:
	@docker-compose logs -f $(SERVICE)

## Show status of all services
status:
	@echo "📊 Service Status:"
	@docker-compose ps

## Test the system by creating a user
test:
	@echo "🧪 Testing user creation..."
	@sleep 2
	@curl -X POST http://localhost:8080/user/create \
		-H "Content-Type: application/json" \
		-d '{"email": "test@example.com", "name": "Test User"}' \
		-w "\n" || echo "❌ Test failed - make sure services are running (make start)"
	@echo ""
	@echo "✅ Check the emailservice logs to see the email notification:"
	@echo "  make logs-service SERVICE=emailservice"

## Clean up Docker resources
clean:
	@echo "🧹 Cleaning up Docker resources..."
	@docker-compose down -v --remove-orphans
	@docker system prune -f
	@echo "✅ Cleanup complete!"

## Development helpers
dev-webserver:
	@echo "🔧 Starting webserver in development mode..."
	@go run cmd/webserver/main.go

dev-emailservice:
	@echo "🔧 Starting emailservice in development mode..."
	@go run cmd/emailservice/main.go

## Health check for all services
health:
	@echo "🏥 Checking service health..."
	@echo "Web Server:"
	@curl -s http://localhost:8080/health | jq . || echo "❌ Web server not responding"
	@echo ""
	@echo "Kafka UI:"
	@curl -s -o /dev/null -w "%{http_code}" http://localhost:8090 | grep -q "200" && echo "✅ Kafka UI is running" || echo "❌ Kafka UI not responding"

## View real-time logs for specific services
logs-kafka:
	@docker-compose logs -f kafka

logs-webserver:
	@docker-compose logs -f webserver

logs-emailservice:
	@docker-compose logs -f emailservice

## Quick commands for development
quick-test: start
	@sleep 10
	@make test

## Show Docker images sizes
images:
	@echo "📦 Docker Images:"
	@docker images | grep kafka