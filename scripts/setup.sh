#!/bin/bash

set -e

echo "🚀 Setting up Go gRPC Microservice Project"
echo "=========================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}✓${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}⚠${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
}

# Check if Git is installed
if ! command -v git &> /dev/null; then
    print_error "Git is not installed. Please install Git first."
    exit 1
fi

# Check if we're already in a git repository
if [ -d ".git" ]; then
    print_warning "This directory is already a Git repository."
else
    echo "Initializing Git repository..."
    git init
    print_status "Git repository initialized"
fi

# Create initial commit
echo "Adding files to Git..."
git add .
git commit -m "Initial commit: Go gRPC microservice with Docker and CI/CD"
print_status "Initial commit created"

# Instructions for GitHub setup
echo ""
echo "📋 Next Steps:"
echo "=============="
echo ""
echo "1. Create a new repository on GitHub:"
echo "   - Go to https://github.com/new"
echo "   - Repository name: go-grpc-microservice"
echo "   - Description: Go gRPC microservice with PostgreSQL, Prometheus, and CI/CD"
echo "   - Set to Public"
echo "   - Don't initialize with README, .gitignore, or license (we already have these)"
echo ""
echo "2. Connect your local repository to GitHub:"
echo "   git remote add origin https://github.com/YOUR_USERNAME/go-grpc-microservice.git"
echo "   git branch -M main"
echo "   git push -u origin main"
echo ""
echo "3. Set up GitHub Secrets for CI/CD:"
echo "   - Go to your repository on GitHub"
echo "   - Settings → Secrets and variables → Actions"
echo "   - Add these secrets:"
echo "     * DOCKER_USERNAME: Your Docker Hub username"
echo "     * DOCKER_PASSWORD: Your Docker Hub password"
echo ""
echo "4. Start the development environment:"
echo "   make docker-up"
echo ""
echo "5. Test the service:"
echo "   # Health check"
echo "   curl http://localhost:9090/health"
echo ""
echo "   # gRPC health check (requires grpcurl)"
echo "   grpcurl -plaintext localhost:8080 user.UserService/HealthCheck"
echo ""
echo "🎉 Your Go gRPC microservice is ready!"
echo ""
echo "Access points:"
echo "- gRPC Server: localhost:8080"
echo "- Metrics: http://localhost:9090/metrics"
echo "- Health Check: http://localhost:9090/health"
echo "- Prometheus: http://localhost:9091"
echo "- Grafana: http://localhost:3000 (admin/admin)"
echo ""
echo "For more information, see README.md"
