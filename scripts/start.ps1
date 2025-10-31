# Image Service Startup Script for Windows PowerShell

Write-Host "Starting Image Service..." -ForegroundColor Green

# Check if Go is installed
try {
    $goVersion = go version
    Write-Host "Go version: $goVersion" -ForegroundColor Yellow
} catch {
    Write-Host "Error: Go is not installed. Please install Go 1.21 or later." -ForegroundColor Red
    exit 1
}

# Check if Docker is running
try {
    docker info | Out-Null
    Write-Host "Docker is running" -ForegroundColor Yellow
} catch {
    Write-Host "Error: Docker is not running. Please start Docker Desktop." -ForegroundColor Red
    exit 1
}

# Start MinIO if not running
Write-Host "Starting MinIO..." -ForegroundColor Yellow
docker-compose up -d minio

# Wait for MinIO to be ready
Write-Host "Waiting for MinIO to be ready..." -ForegroundColor Yellow
$timeout = 60
$counter = 0
do {
    Start-Sleep -Seconds 1
    $counter++
    try {
        $response = Invoke-WebRequest -Uri "http://localhost:9000/minio/health/live" -TimeoutSec 1 -ErrorAction SilentlyContinue
        if ($response.StatusCode -eq 200) {
            break
        }
    } catch {
        # Continue waiting
    }
} while ($counter -lt $timeout)

if ($counter -eq $timeout) {
    Write-Host "Error: MinIO failed to start within $timeout seconds" -ForegroundColor Red
    exit 1
}

Write-Host "MinIO is ready!" -ForegroundColor Green

# Setup MinIO bucket
Write-Host "Setting up MinIO bucket..." -ForegroundColor Yellow
docker-compose up -d minio-client

# Install dependencies
Write-Host "Installing dependencies..." -ForegroundColor Yellow
go mod download

# Generate Swagger docs
Write-Host "Generating Swagger documentation..." -ForegroundColor Yellow
try {
    swag init -g main.go -o ./docs
    Write-Host "Swagger documentation generated" -ForegroundColor Green
} catch {
    Write-Host "Warning: swag not found. Install with: go install github.com/swaggo/swag/cmd/swag@latest" -ForegroundColor Yellow
}

# Start the service
Write-Host "Starting Image Service on port 8091..." -ForegroundColor Green
Write-Host "API Documentation: http://localhost:8091/swagger/index.html" -ForegroundColor Cyan
Write-Host "MinIO Console: http://localhost:9001 (minioadmin/minioadmin)" -ForegroundColor Cyan
go run main.go
