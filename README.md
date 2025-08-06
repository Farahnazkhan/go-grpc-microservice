# Go gRPC Microservice

A complete Go gRPC microservice project with PostgreSQL, Prometheus monitoring, Docker containerization, and CI/CD pipeline.

## 🚀 Features

- **gRPC API** with Protocol Buffers
- **PostgreSQL** database with migrations
- **Prometheus** metrics and monitoring
- **Grafana** dashboards for visualization
- **Docker** containerization
- **CI/CD** pipeline with GitHub Actions
- **Health checks** and graceful shutdown
- **Structured logging**
- **Unit tests** with coverage

## 📋 Prerequisites

- Go 1.24 or later
- Docker and Docker Compose
- Protocol Buffers compiler (protoc)
- Git

## 🛠️ Local Development Setup

### 1. Clone the Repository

```bash
git clone https://github.com/your-username/go-grpc-microservice.git
cd go-grpc-microservice
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Generate Protocol Buffer Code

```bash
make proto
```

### 4. Run with Docker Compose

```bash
# Start all services (database, gRPC server, Prometheus, Grafana)
make docker-up

# View logs
make logs

# Stop all services
make docker-down
```

### 5. Run Locally (without Docker)

```bash
# Start PostgreSQL database only
docker run --name postgres-dev -e POSTGRES_DB=userservice -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -p 5432:5432 -d postgres:16-alpine

# Run migrations (if you have migrate tool installed)
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/userservice?sslmode=disable" up

# Start the server
make run
```

## 🏗️ Project Structure

```
.
├── cmd/
│   └── server/           # Application entrypoint
├── internal/
│   ├── handler/          # gRPC handlers
│   ├── repository/       # Data access layer
│   └── service/          # Business logic layer
├── pkg/
│   ├── config/           # Configuration management
│   ├── database/         # Database connection
│   └── metrics/          # Prometheus metrics
├── proto/                # Protocol buffer definitions
├── migrations/           # Database migrations
├── monitoring/           # Prometheus and Grafana configs
├── .github/workflows/    # CI/CD pipelines
├── docker-compose.yml    # Local development environment
├── Dockerfile           # Container image definition
└── Makefile            # Build automation
```

## 🌐 API Endpoints

### gRPC Service (Port 8080)

- `CreateUser` - Create a new user
- `GetUser` - Get user by ID
- `ListUsers` - List users with pagination
- `UpdateUser` - Update existing user
- `DeleteUser` - Delete user
- `HealthCheck` - Service health check

### HTTP Endpoints (Port 9090)

- `/metrics` - Prometheus metrics
- `/health` - HTTP health check

### Monitoring

- **Prometheus**: http://localhost:9091
- **Grafana**: http://localhost:3000 (admin/admin)

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
go test -v -race -coverprofile=coverage.out ./...

# View coverage report
go tool cover -html=coverage.out
```

## 📊 Monitoring and Observability

### Prometheus Metrics

The service exposes the following metrics:

- `grpc_requests_total` - Total number of gRPC requests
- `grpc_request_duration_seconds` - Duration of gRPC requests
- `database_connections` - Number of database connections

### Grafana Dashboards

Access Grafana at http://localhost:3000 with credentials `admin/admin` to view:

- Service performance metrics
- Database connection stats
- Request rate and error rate
- Response time percentiles

## 🐳 Docker Deployment

### Build Docker Image

```bash
make docker-build
```

### Push to Registry

```bash
docker tag go-grpc-microservice your-registry/go-grpc-microservice:latest
docker push your-registry/go-grpc-microservice:latest
```

## 🔄 CI/CD Pipeline

The GitHub Actions workflow includes:

1. **Testing** - Run unit tests with PostgreSQL
2. **Linting** - Code quality checks with golangci-lint
3. **Security** - Security scanning with Gosec
4. **Build & Push** - Docker image build and push to registry
5. **Deploy** - Automated deployment to staging and production

### Required Secrets

Add these secrets to your GitHub repository:

- `DOCKER_USERNAME` - Docker Hub username
- `DOCKER_PASSWORD` - Docker Hub password

## 🔧 Configuration

The service can be configured via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | gRPC server port |
| `SERVER_HOST` | `0.0.0.0` | Server host |
| `DB_HOST` | `localhost` | Database host |
| `DB_PORT` | `5432` | Database port |
| `DB_USER` | `postgres` | Database user |
| `DB_PASSWORD` | `postgres` | Database password |
| `DB_NAME` | `userservice` | Database name |
| `DB_SSLMODE` | `disable` | Database SSL mode |
| `METRICS_PORT` | `9090` | Metrics server port |
| `METRICS_PATH` | `/metrics` | Metrics endpoint path |

## 🏃‍♂️ Running the Project

### Quick Start

```bash
# Clone and setup
git clone <repository-url>
cd go-grpc-microservice

# Start everything with Docker
make docker-up

# Test the service
grpcurl -plaintext localhost:8080 user.UserService/HealthCheck
```

### Available Make Commands

```bash
make help              # Show available commands
make proto             # Generate protobuf code
make build             # Build the application
make run               # Run the application
make test              # Run tests
make docker-build      # Build Docker image
make docker-up         # Start with Docker Compose
make docker-down       # Stop Docker Compose services
make logs              # View service logs
make clean             # Clean generated files
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## 📝 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🐛 Troubleshooting

### Common Issues

1. **Port already in use**: Change the ports in docker-compose.yml
2. **Database connection failed**: Ensure PostgreSQL is running and accessible
3. **Proto generation failed**: Install protoc and required plugins

### Useful Commands

```bash
# Check if service is running
curl http://localhost:9090/health

# View database
docker exec -it go-grpc-postgres psql -U postgres -d userservice

# View logs
docker logs go-grpc-server
```

## 📈 Next Steps

This is a foundation for learning. Consider adding:

- Authentication and authorization
- Rate limiting
- Distributed tracing
- Message queues
- Kubernetes deployment
- Advanced monitoring and alerting
- API documentation with swagger/OpenAPI
