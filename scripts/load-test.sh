#!/bin/bash

# Simple load testing script for the gRPC service
# Requires grpcurl to be installed

set -e

GRPC_SERVER="localhost:8080"
NUM_REQUESTS=100
CONCURRENT_REQUESTS=10

echo "🔥 Load Testing Go gRPC Service"
echo "==============================="
echo "Server: $GRPC_SERVER"
echo "Total Requests: $NUM_REQUESTS"
echo "Concurrent Requests: $CONCURRENT_REQUESTS"
echo ""

# Check if grpcurl is installed
if ! command -v grpcurl &> /dev/null; then
    echo "❌ grpcurl is not installed."
    echo "Install it with: brew install grpcurl"
    exit 1
fi

# Health check first
echo "🏥 Health Check..."
grpcurl -plaintext $GRPC_SERVER user.UserService/HealthCheck

echo ""
echo "🚀 Starting load test..."

# Function to create a user
create_user() {
    local id=$1
    grpcurl -plaintext -d "{\"name\":\"User$id\",\"email\":\"user$id@example.com\"}" \
        $GRPC_SERVER user.UserService/CreateUser > /dev/null 2>&1
}

# Function to run concurrent requests
run_load_test() {
    local start_time=$(date +%s)
    
    # Create users concurrently
    for ((i=1; i<=NUM_REQUESTS; i++)); do
        create_user $i &
        
        # Limit concurrent requests
        if (( i % CONCURRENT_REQUESTS == 0 )); then
            wait
        fi
    done
    
    # Wait for remaining requests
    wait
    
    local end_time=$(date +%s)
    local duration=$((end_time - start_time))
    
    echo "✅ Load test completed!"
    echo "Duration: ${duration}s"
    echo "Requests per second: $((NUM_REQUESTS / duration))"
}

# Run the load test
run_load_test

echo ""
echo "📊 Check metrics at: http://localhost:9090/metrics"
echo "📈 View dashboard at: http://localhost:3000"
