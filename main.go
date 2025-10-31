package main

import (
	"log"

	"github.com/ChienDang0807/haimuoi2-image-serivce/internal/config"
	"github.com/ChienDang0807/haimuoi2-image-serivce/internal/handlers"
	"github.com/ChienDang0807/haimuoi2-image-serivce/internal/middleware"
	"github.com/ChienDang0807/haimuoi2-image-serivce/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Image Service API
// @version 1.0
// @description A microservice for image management with MinIO storage
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8091
// @BasePath /api/v1
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Load configuration
	cfg := config.Load()

	// Setup logger
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	// Initialize MinIO service
	minioService, err := services.NewMinIOService(cfg)
	if err != nil {
		log.Fatal("Failed to initialize MinIO service:", err)
	}

	// Initialize image service
	imageService := services.NewImageService(minioService, logger)

	// Initialize handlers
	imageHandler := handlers.NewImageHandler(imageService, logger)

	// Setup Gin router
	router := setupRouter(imageHandler, logger)

	// Start server
	port := viper.GetString("server.port")
	logger.Infof("Starting server on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func setupRouter(imageHandler *handlers.ImageHandler, logger *logrus.Logger) *gin.Engine {
	// Set Gin mode
	if viper.GetString("server.mode") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.RequestLogger(logger))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API routes
	v1 := router.Group("/api/v1")
	{
		// Image routes
		images := v1.Group("/images")
		{
			images.POST("/upload", imageHandler.UploadImage)
			images.GET("/:id", imageHandler.GetImage)
			images.DELETE("/:id", imageHandler.DeleteImage)
			images.GET("/:id/download", imageHandler.DownloadImage)
			images.POST("/:id/resize", imageHandler.ResizeImage)
			images.GET("/", imageHandler.ListImages)
		}

		// Admin routes (protected)
		admin := v1.Group("/admin")
		admin.Use(middleware.AuthRequired())
		{
			admin.GET("/stats", imageHandler.GetStats)
			admin.DELETE("/cleanup", imageHandler.Cleanup)
		}
	}

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
