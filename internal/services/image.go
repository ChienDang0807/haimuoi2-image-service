package services

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"github.com/ChienDang0807/haimuoi2-image-serivce/internal/models"
	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type ImageService struct {
	minioService *MinIOService
	logger       *logrus.Logger
}

func NewImageService(minioService *MinIOService, logger *logrus.Logger) *ImageService {
	return &ImageService{
		minioService: minioService,
		logger:       logger,
	}
}

func (s *ImageService) UploadImage(ctx context.Context, file *multipart.FileHeader, req *models.ImageUploadRequest) (*models.Image, error) {
	// Open uploaded file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	// Read file content
	fileContent, err := io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("failed to read file content: %w", err)
	}

	// Validate image
	img, _, err := s.validateImage(fileContent)
	if err != nil {
		return nil, fmt.Errorf("invalid image: %w", err)
	}

	// Get image dimensions
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Generate unique object key
	imageID := uuid.New()
	objectKey := fmt.Sprintf("images/%s/%s", req.Category, imageID.String())

	// Upload to MinIO
	if err := s.minioService.UploadObject(ctx, objectKey, bytes.NewReader(fileContent), int64(len(fileContent)), file.Header.Get("Content-Type")); err != nil {
		return nil, fmt.Errorf("failed to upload to MinIO: %w", err)
	}

	// Generate URL
	url, err := s.minioService.GetObjectURL(objectKey, 24*time.Hour)
	if err != nil {
		s.logger.Warnf("Failed to generate presigned URL: %v", err)
		url = fmt.Sprintf("/api/v1/images/%s", imageID.String())
	}

	// Create image record
	imageRecord := &models.Image{
		ID:           imageID,
		Filename:     file.Filename,
		OriginalName: file.Filename,
		ContentType:  file.Header.Get("Content-Type"),
		Size:         file.Size,
		Width:        width,
		Height:       height,
		Bucket:       s.minioService.bucketName,
		ObjectKey:    objectKey,
		URL:          url,
		Category:     req.Category,
		Tags:         req.Tags,
		Metadata:    req.Metadata,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	s.logger.Infof("Successfully uploaded image %s with ID %s", file.Filename, imageID.String())
	return imageRecord, nil
}

func (s *ImageService) GetImage(ctx context.Context, imageID string) (*models.Image, error) {
	// In a real implementation, you would fetch from database
	// For now, we'll simulate by trying to get object info from MinIO
    
	// List objects to find the one with matching ID
	objectCh := s.minioService.ListObjects(ctx, "images/")
	for obj := range objectCh {
		if obj.Err != nil {
			continue
		}
		if strings.Contains(obj.Key, imageID) {
			// Found the object, return image info
			url, _ := s.minioService.GetObjectURL(obj.Key, 24*time.Hour)
			return &models.Image{
				ID:          uuid.MustParse(imageID),
				ObjectKey:   obj.Key,
				URL:         url,
				Size:        obj.Size,
				ContentType: obj.ContentType,
				CreatedAt:   obj.LastModified,
			}, nil
		}
	}

	return nil, fmt.Errorf("image not found")
}

func (s *ImageService) DownloadImage(ctx context.Context, imageID string) (io.ReadCloser, *models.Image, error) {
	imgRec, err := s.GetImage(ctx, imageID)
	if err != nil {
		return nil, nil, err
	}

	object, err := s.minioService.GetObject(ctx, imgRec.ObjectKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get object from MinIO: %w", err)
	}

	return object, imgRec, nil
}

func (s *ImageService) DeleteImage(ctx context.Context, imageID string) error {
	imgRec, err := s.GetImage(ctx, imageID)
	if err != nil {
		return err
	}

	if err := s.minioService.DeleteObject(ctx, imgRec.ObjectKey); err != nil {
		return fmt.Errorf("failed to delete object from MinIO: %w", err)
	}

	s.logger.Infof("Successfully deleted image %s", imageID)
	return nil
}

func (s *ImageService) ResizeImage(ctx context.Context, imageID string, req *models.ImageResizeRequest) (*models.Image, error) {
	// Get original image
	orig, err := s.GetImage(ctx, imageID)
	if err != nil {
		return nil, err
	}

	// Download original image
	object, err := s.minioService.GetObject(ctx, orig.ObjectKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get original image: %w", err)
	}
	defer object.Close()

	// Read image data
	imageData, err := io.ReadAll(object)
	if err != nil {
		return nil, fmt.Errorf("failed to read image data: %w", err)
	}

	// Decode image
	img, _, err := image.Decode(bytes.NewReader(imageData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	// Resize image
	resized := imaging.Resize(img, req.Width, req.Height, imaging.Lanczos)

	// Encode resized image
	var buf bytes.Buffer
	format := strings.ToLower(req.Format)
	if format == "" {
		format = "jpeg"
	}

	switch format {
	case "png":
		err = png.Encode(&buf, resized)
	case "jpeg", "jpg":
		err = jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 90})
	default:
		err = jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 90})
	}

	if err != nil {
		return nil, fmt.Errorf("failed to encode resized image: %w", err)
	}

	// Generate new object key for resized image
	resizedID := uuid.New()
	resizedObjectKey := fmt.Sprintf("images/resized/%s_%dx%d.%s", resizedID.String(), req.Width, req.Height, format)

	// Upload resized image
	contentType := fmt.Sprintf("image/%s", format)
	if err := s.minioService.UploadObject(ctx, resizedObjectKey, &buf, int64(buf.Len()), contentType); err != nil {
		return nil, fmt.Errorf("failed to upload resized image: %w", err)
	}

	// Generate URL for resized image
	url, err := s.minioService.GetObjectURL(resizedObjectKey, 24*time.Hour)
	if err != nil {
		url = fmt.Sprintf("/api/v1/images/%s", resizedID.String())
	}

	// Create resized image record
	resizedImage := &models.Image{
		ID:          resizedID,
		Filename:    fmt.Sprintf("resized_%dx%d_%s", req.Width, req.Height, orig.Filename),
		ContentType: contentType,
		Size:        int64(buf.Len()),
		Width:       req.Width,
		Height:      req.Height,
		Bucket:      s.minioService.bucketName,
		ObjectKey:   resizedObjectKey,
		URL:         url,
		Category:    "resized",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	s.logger.Infof("Successfully created resized image %dx%d for %s", req.Width, req.Height, imageID)
	return resizedImage, nil
}

func (s *ImageService) ListImages(ctx context.Context, category string, limit, offset int) (*models.ImageListResponse, error) {
	// In a real implementation, you would query the database
	// For now, we'll list objects from MinIO
	prefix := "images/"
	if category != "" {
		prefix = fmt.Sprintf("images/%s/", category)
	}

	var images []models.Image
	total := 0

	objectCh := s.minioService.ListObjects(ctx, prefix)
	for obj := range objectCh {
		if obj.Err != nil {
			continue
		}

		total++
		if offset > 0 && total <= offset {
			continue
		}
		if limit > 0 && len(images) >= limit {
			break
		}

		url, _ := s.minioService.GetObjectURL(obj.Key, 24*time.Hour)
		imgModel := models.Image{
			ObjectKey:   obj.Key,
			URL:         url,
			Size:        obj.Size,
			ContentType: obj.ContentType,
			CreatedAt:   obj.LastModified,
		}
		images = append(images, imgModel)
	}

	// Compute page safely (avoid divide by zero)
	page := 1
	if limit > 0 {
		page = offset/limit + 1
	}

	return &models.ImageListResponse{
		Images: images,
		Total:  total,
		Page:   page,
		Limit:  limit,
	}, nil
}

func (s *ImageService) validateImage(data []byte) (image.Image, string, error) {
	// Decode image to validate
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", fmt.Errorf("invalid image format: %w", err)
	}

	// Check if format is supported
	supportedFormats := map[string]bool{
		"jpeg": true,
		"jpg":  true,
		"png":  true,
		"gif":  true,
		"webp": true,
	}

	if !supportedFormats[format] {
		return nil, "", fmt.Errorf("unsupported image format: %s", format)
	}

	return img, format, nil
}

func (s *ImageService) GetStats(ctx context.Context) (*models.ImageStats, error) {
	// In a real implementation, you would query the database
	// For now, we'll calculate from MinIO objects
	stats := &models.ImageStats{
		ImagesByType:  make(map[string]int64),
		ImagesByMonth: make(map[string]int64),
	}

	objectCh := s.minioService.ListObjects(ctx, "images/")
	for obj := range objectCh {
		if obj.Err != nil {
			continue
		}

		stats.TotalImages++
		stats.TotalSize += obj.Size

		// Count by content type
		if obj.ContentType != "" {
			stats.ImagesByType[obj.ContentType]++
		}

		// Count by month
		month := obj.LastModified.Format("2006-01")
		stats.ImagesByMonth[month]++
	}

	return stats, nil
}
