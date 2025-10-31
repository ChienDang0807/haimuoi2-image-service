#!/bin/bash

# Image Service Startup Script

set -e

echo "Starting Image Service..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

# Check if Docker is running
if ! docker info &> /dev/null; then
    echo "Error: Docker is not running. Please start Docker."
    exit 1
fi

# Start MinIO if not running
echo "Starting MinIO..."
docker-compose up -d minio

# Wait for MinIO to be ready
echo "Waiting for MinIO to be ready..."
timeout=60
counter=0
while ! curl -s http://localhost:9000/minio/health/live &> /dev/null; do
    if [ $counter -eq $timeout ]; then
        echo "Error: MinIO failed to start within $timeout seconds"
        exit 1
    fi
    sleep 1
    counter=$((counter + 1))
done

echo "MinIO is ready!"

# Setup MinIO bucket
echo "Setting up MinIO bucket..."
docker-compose up -d minio-client

# Install dependencies
echo "Installing dependencies..."
go mod download

# Generate Swagger docs
echo "Generating Swagger documentation..."
if command -v swag &> /dev/null; then
    swag init -g main.go -o ./docs
else
    echo "Warning: swag not found. Install with: go install github.com/swaggo/swag/cmd/swag@latest"
fi

# Start the service
echo "Starting Image Service on port 8091..."
go run main.go
