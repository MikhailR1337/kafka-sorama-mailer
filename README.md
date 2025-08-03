# Kafka Microservices Demo

A simple microservices architecture demonstrating:
- Web server with user creation endpoint
- Kafka messaging for event-driven communication
- Email service consuming events from Kafka

## Architecture

```
Web Server (Port 8080) -> Kafka (user-created topic) -> Email Service
     |                                                       |
     v                                                       v
POST /user/create                                    Email to megatest@gmail.com
```

## Services

### 1. Web Server (`cmd/webserver`)
- HTTP server with Gin framework
- POST `/user/create` endpoint
- Publishes user creation events to Kafka
- Runs on port 8080

### 2. Email Service (`cmd/emailservice`)
- Consumes user creation events from Kafka
- Sends welcome emails (currently logs email content for demo)
- Configured to send notifications to `megatest@gmail.com`

### 3. Shared Packages
- `pkg/models`: Data structures for user events and API requests/responses
- `pkg/kafka`: Kafka producer and consumer utilities

## Quick Start

### 🚀 One Command to Start Everything!

```bash
make start
```

That's it! This single command will:
- Start Kafka and Zookeeper
- Build and start the web server
- Build and start the email service  
- Start Kafka UI for monitoring

### 🧪 Test the System

Create a new user:

```bash
# Quick test command
make test

# Or manually:
curl -X POST http://localhost:8080/user/create \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "name": "John Doe"
  }'
```

Expected response:
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "message": "User John Doe created successfully"
}
```

The email service will automatically receive the event and log the email notification.

## 🔧 Available Make Commands

- `make start` - Start all services with one command
- `make stop` - Stop all services  
- `make restart` - Restart all services
- `make test` - Test the system by creating a user
- `make logs` - Show logs for all services
- `make status` - Show status of all services
- `make clean` - Clean up Docker resources
- `make help` - Show all available commands

## 🐳 Docker Architecture

All services run in Docker containers:
- **webserver**: Go web server (port 8080)
- **emailservice**: Go email service  
- **kafka**: Apache Kafka (port 9092)
- **zookeeper**: Kafka dependency (port 2181)
- **kafka-ui**: Web UI for Kafka (port 8090)

Services automatically wait for dependencies using health checks.

## API Endpoints

### POST /user/create
Create a new user and trigger email notification.

**Request Body:**
```json
{
  "email": "user@example.com",
  "name": "User Name"
}
```

**Response (201 Created):**
```json
{
  "user_id": "uuid-here",
  "message": "User Name created successfully"
}
```

**Response (400 Bad Request):**
```json
{
  "error": "Invalid request body",
  "details": "validation error details"
}
```

### GET /health
Health check endpoint for the web server.

**Response:**
```json
{
  "status": "healthy",
  "service": "webserver",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## Kafka Topics

- **user-created**: Contains user creation events with user details

## Monitoring

### Kafka UI
Access the Kafka UI at: http://localhost:8090

This provides a web interface to:
- View topics and messages
- Monitor consumer groups
- Check broker health

### Logs
Both services provide detailed logging:
- Web server: HTTP requests, Kafka publishing
- Email service: Message consumption, email processing

## Configuration

### Environment Variables (Optional)
You can customize the configuration by modifying the constants in the source code:

**Web Server (`cmd/webserver/main.go`):**
- `KafkaBroker`: Kafka broker address (default: localhost:9092)
- `UserTopic`: Topic name (default: user-created)
- `ServerPort`: HTTP server port (default: :8080)

**Email Service (`cmd/emailservice/main.go`):**
- `KafkaBroker`: Kafka broker address (default: localhost:9092)
- `UserTopic`: Topic name (default: user-created)
- `ConsumerGroup`: Consumer group ID (default: email-service)
- `ToEmail`: Recipient email (default: megatest@gmail.com)

## 💻 Development

### Local Development
If you want to run services locally (without Docker):

```bash
# Terminal 1: Start Kafka only
docker-compose up -d kafka zookeeper kafka-ui

# Terminal 2: Run web server locally  
make dev-webserver

# Terminal 3: Run email service locally
make dev-emailservice
```

### Project Structure
```
kafka/
├── cmd/
│   ├── webserver/        # Web server application
│   └── emailservice/     # Email service application
├── pkg/
│   ├── models/           # Shared data models
│   └── kafka/            # Kafka utilities
├── docker-compose.yaml   # Multi-service orchestration
├── Dockerfile           # Multi-stage build for Go services
├── Makefile            # Management commands
├── .dockerignore       # Docker build optimization
├── go.mod
└── README.md
```

### Building
```bash
# Build web server
go build -o bin/webserver cmd/webserver/main.go

# Build email service  
go build -o bin/emailservice cmd/emailservice/main.go
```

### Testing
```bash
# Run all tests
go test ./...

# Test with verbose output
go test -v ./...
```

## Production Considerations

1. **Email Configuration**: Update SMTP settings in the email service for real email delivery
2. **Error Handling**: Add retry logic and dead letter queues
3. **Security**: Add authentication and authorization
4. **Monitoring**: Integrate with monitoring solutions (Prometheus, etc.)
5. **Scaling**: Use multiple instances and proper load balancing
6. **Configuration**: Use environment variables or config files instead of constants

## Troubleshooting

### Kafka Connection Issues
```bash
# Check if Kafka is running
docker-compose ps

# View Kafka logs
docker-compose logs kafka

# Restart Kafka services
docker-compose restart
```

### Port Conflicts
If port 8080 or 9092 is already in use, modify the configuration or stop the conflicting service.

### Dependencies
Make sure you have Go 1.24+ installed and run `go mod tidy` to install dependencies.