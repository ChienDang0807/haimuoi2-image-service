# Image Service

A microservice for image management built with Go, using MinIO for object storage. This service provides image upload, download, resizing, and management capabilities.

## Features

- **Image Upload**: Upload images with metadata and categorization
- **Image Download**: Download original or processed images
- **Image Resizing**: Create resized versions of images
- **Image Management**: List, delete, and organize images
- **MinIO Integration**: Store images in MinIO object storage
- **Image Processing**: Built-in image validation and processing
- **REST API**: Complete REST API with Swagger documentation
- **Authentication**: JWT-based authentication for admin operations
- **Docker Support**: Full Docker and Docker Compose support

## API Endpoints

### Image Operations
- `POST /api/v1/images/upload` - Upload an image
- `GET /api/v1/images/{id}` - Get image information
- `GET /api/v1/images/{id}/download` - Download an image
- `DELETE /api/v1/images/{id}` - Delete an image
- `POST /api/v1/images/{id}/resize` - Resize an image
- `GET /api/v1/images` - List images with pagination

### Admin Operations (Protected)
- `GET /api/v1/admin/stats` - Get image statistics
- `DELETE /api/v1/admin/cleanup` - Cleanup old images

## Quick Start

### Prerequisites
- Go 1.21+
- Docker and Docker Compose
- MinIO (included in Docker Compose)

### Development Setup

1. **Clone and setup**:
   ```bash
   cd image-service
   make deps
   make install-tools
   ```

2. **Start MinIO**:
   ```bash
   make dev-setup
   ```

3. **Run the service**:
   ```bash
   make run
   ```

4. **Access services**:
   - API: http://localhost:8091
   - Swagger UI: http://localhost:8091/swagger/index.html
   - MinIO Console: http://localhost:9001 (minioadmin/minioadmin)

### Docker Setup

1. **Build and run**:
   ```bash
   make docker-run
   ```

2. **View logs**:
   ```bash
   make docker-logs
   ```

3. **Stop services**:
   ```bash
   make docker-stop
   ```

## Configuration

The service can be configured via:
- Configuration file: `configs/config.yaml`
- Environment variables
- Command line flags

### Environment Variables

```bash
# Server
SERVER_PORT=8091
SERVER_MODE=debug

# MinIO
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY_ID=minioadmin
MINIO_SECRET_ACCESS_KEY=minioadmin
MINIO_USE_SSL=false
MINIO_BUCKET_NAME=images

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRATION=3600
```

## API Usage Examples

### Upload Image
```bash
curl -X POST http://localhost:8091/api/v1/images/upload \
  -F "file=@image.jpg" \
  -F "category=products" \
  -F "tags=featured,new"
```

### Get Image Info
```bash
curl http://localhost:8091/api/v1/images/{image-id}
```

### Download Image
```bash
curl -O http://localhost:8091/api/v1/images/{image-id}/download
```

### Resize Image
```bash
curl -X POST http://localhost:8091/api/v1/images/{image-id}/resize \
  -H "Content-Type: application/json" \
  -d '{"width": 300, "height": 300, "format": "jpeg"}'
```

### List Images
```bash
curl "http://localhost:8091/api/v1/images?category=products&limit=10&offset=0"
```

## Image Processing

The service supports:
- **Formats**: JPEG, PNG, GIF, WebP
- **Resizing**: Lanczos algorithm for high-quality resizing
- **Validation**: Automatic image format and size validation
- **Metadata**: Store and retrieve image metadata

## Storage

Images are stored in MinIO with the following structure:
```
images/
├── products/
│   ├── {uuid}.jpg
│   └── {uuid}.png
├── avatars/
│   └── {uuid}.jpg
└── resized/
    ├── {uuid}_300x300.jpg
    └── {uuid}_150x150.png
```

## Security

- JWT authentication for admin operations
- File type validation
- Size limits for uploads
- CORS support
- Request logging

## Development

### Code Structure
```
image-service/
├── main.go                 # Application entry point
├── internal/
│   ├── config/            # Configuration management
│   ├── handlers/         # HTTP handlers
│   ├── middleware/       # HTTP middleware
│   ├── models/          # Data models
│   └── services/        # Business logic
├── configs/              # Configuration files
├── docs/                # Swagger documentation
└── tests/               # Test files
```

### Testing
```bash
# Run tests
make test

# Run tests with coverage
make test-coverage
```

### Code Quality
```bash
# Format code
make fmt

# Lint code
make lint
```

## Production Deployment

1. **Build for production**:
   ```bash
   make prod-build
   ```

2. **Configure environment variables**

3. **Deploy with Docker**:
   ```bash
   docker-compose -f docker-compose.prod.yml up -d
   ```

## Monitoring

The service includes:
- Health check endpoint: `/health`
- Request logging
- Error tracking
- Performance metrics

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.
