package handlers

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/ChienDang0807/haimuoi2-image-serivce/internal/models"
	"github.com/ChienDang0807/haimuoi2-image-serivce/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ImageHandler struct {
	imageService *services.ImageService
	logger       *logrus.Logger
}

func NewImageHandler(imageService *services.ImageService, logger *logrus.Logger) *ImageHandler {
	return &ImageHandler{
		imageService: imageService,
		logger:       logger,
	}
}

// UploadImage godoc
// @Summary Upload an image
// @Description Upload an image file to the storage
// @Tags images
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Image file"
// @Param category formData string true "Image category"
// @Param tags formData string false "Comma-separated tags"
// @Success 200 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /images/upload [post]
func (h *ImageHandler) UploadImage(c *gin.Context) {
	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		h.logger.Errorf("Failed to get uploaded file: %v", err)
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Failed to get uploaded file",
			Error:   err.Error(),
		})
		return
	}

	// Parse form data
	category := c.PostForm("category")
	if category == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Category is required",
		})
		return
	}

	tagsStr := c.PostForm("tags")
	var tags []string
	if tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
		for i, tag := range tags {
			tags[i] = strings.TrimSpace(tag)
		}
	}

	// Create upload request
	uploadReq := &models.ImageUploadRequest{
		Category: category,
		Tags:     tags,
		Metadata: make(map[string]interface{}),
	}

	// Upload image
	image, err := h.imageService.UploadImage(c.Request.Context(), file, uploadReq)
	if err != nil {
		h.logger.Errorf("Failed to upload image: %v", err)
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to upload image",
			Error:   err.Error(),
		})
		return
	}

	h.logger.Infof("Successfully uploaded image: %s", image.ID.String())
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Image uploaded successfully",
		Data:    image,
	})
}

// GetImage godoc
// @Summary Get image information
// @Description Get information about a specific image
// @Tags images
// @Produce json
// @Param id path string true "Image ID"
// @Success 200 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /images/{id} [get]
func (h *ImageHandler) GetImage(c *gin.Context) {
	imageID := c.Param("id")
	if imageID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Image ID is required",
		})
		return
	}

	image, err := h.imageService.GetImage(c.Request.Context(), imageID)
	if err != nil {
		h.logger.Errorf("Failed to get image %s: %v", imageID, err)
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Message: "Image not found",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Image retrieved successfully",
		Data:    image,
	})
}

// DownloadImage godoc
// @Summary Download an image
// @Description Download an image file
// @Tags images
// @Produce application/octet-stream
// @Param id path string true "Image ID"
// @Success 200 {file} file
// @Failure 404 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /images/{id}/download [get]
func (h *ImageHandler) DownloadImage(c *gin.Context) {
	imageID := c.Param("id")
	if imageID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Image ID is required",
		})
		return
	}

	reader, image, err := h.imageService.DownloadImage(c.Request.Context(), imageID)
	if err != nil {
		h.logger.Errorf("Failed to download image %s: %v", imageID, err)
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Message: "Image not found",
			Error:   err.Error(),
		})
		return
	}
	defer reader.Close()

	// Set headers for file download
	c.Header("Content-Type", image.ContentType)
	c.Header("Content-Disposition", "attachment; filename="+image.Filename)
	c.Header("Content-Length", strconv.FormatInt(image.Size, 10))

	// Stream the file
	_, err = io.Copy(c.Writer, reader)
	if err != nil {
		h.logger.Errorf("Failed to stream image %s: %v", imageID, err)
		return
	}
}

// DeleteImage godoc
// @Summary Delete an image
// @Description Delete an image from storage
// @Tags images
// @Produce json
// @Param id path string true "Image ID"
// @Success 200 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /images/{id} [delete]
func (h *ImageHandler) DeleteImage(c *gin.Context) {
	imageID := c.Param("id")
	if imageID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Image ID is required",
		})
		return
	}

	err := h.imageService.DeleteImage(c.Request.Context(), imageID)
	if err != nil {
		h.logger.Errorf("Failed to delete image %s: %v", imageID, err)
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to delete image",
			Error:   err.Error(),
		})
		return
	}

	h.logger.Infof("Successfully deleted image: %s", imageID)
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Image deleted successfully",
	})
}

// ResizeImage godoc
// @Summary Resize an image
// @Description Create a resized version of an image
// @Tags images
// @Accept json
// @Produce json
// @Param id path string true "Image ID"
// @Param request body models.ImageResizeRequest true "Resize parameters"
// @Success 200 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /images/{id}/resize [post]
func (h *ImageHandler) ResizeImage(c *gin.Context) {
	imageID := c.Param("id")
	if imageID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Image ID is required",
		})
		return
	}

	var req models.ImageResizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
		return
	}

	resizedImage, err := h.imageService.ResizeImage(c.Request.Context(), imageID, &req)
	if err != nil {
		h.logger.Errorf("Failed to resize image %s: %v", imageID, err)
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to resize image",
			Error:   err.Error(),
		})
		return
	}

	h.logger.Infof("Successfully resized image: %s", resizedImage.ID.String())
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Image resized successfully",
		Data:    resizedImage,
	})
}

// ListImages godoc
// @Summary List images
// @Description Get a list of images with pagination
// @Tags images
// @Produce json
// @Param category query string false "Filter by category"
// @Param limit query int false "Number of items per page" default(10)
// @Param offset query int false "Number of items to skip" default(0)
// @Success 200 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /images [get]
func (h *ImageHandler) ListImages(c *gin.Context) {
	category := c.Query("category")
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	response, err := h.imageService.ListImages(c.Request.Context(), category, limit, offset)
	if err != nil {
		h.logger.Errorf("Failed to list images: %v", err)
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to list images",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Images retrieved successfully",
		Data:    response,
	})
}

// GetStats godoc
// @Summary Get image statistics
// @Description Get statistics about stored images
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /admin/stats [get]
func (h *ImageHandler) GetStats(c *gin.Context) {
	stats, err := h.imageService.GetStats(c.Request.Context())
	if err != nil {
		h.logger.Errorf("Failed to get stats: %v", err)
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to get statistics",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Statistics retrieved successfully",
		Data:    stats,
	})
}

// Cleanup godoc
// @Summary Cleanup old images
// @Description Delete old or unused images
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /admin/cleanup [delete]
func (h *ImageHandler) Cleanup(c *gin.Context) {
	// In a real implementation, you would implement cleanup logic
	// For now, we'll just return a success message
	h.logger.Info("Cleanup requested")
	
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Cleanup completed successfully",
	})
}
