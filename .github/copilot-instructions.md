# Copilot Instructions

<!-- Use this file to provide workspace-specific custom instructions to Copilot. For more details, visit https://code.visualstudio.com/docs/copilot/copilot-customization#_use-a-githubcopilotinstructionsmd-file -->

This is a Go gRPC microservice project with the following characteristics:

## Project Structure
- **Language**: Go
- **Framework**: gRPC with Protocol Buffers
- **Database**: PostgreSQL (with Docker)
- **Monitoring**: Prometheus metrics
- **Containerization**: Docker
- **CI/CD**: GitHub Actions

## Coding Guidelines
- Follow Go best practices and idiomatic code
- Use proper error handling with detailed error messages
- Implement structured logging
- Add comprehensive unit tests
- Use dependency injection for better testability
- Follow the repository pattern for database operations

## gRPC Guidelines
- Define clear protobuf contracts
- Use proper status codes for error responses
- Implement proper request validation
- Add interceptors for logging and metrics
- Use streaming where appropriate

## Database Guidelines
- Use migrations for schema changes
- Implement proper connection pooling
- Add database health checks
- Use transactions where necessary
- Follow PostgreSQL naming conventions
