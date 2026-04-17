package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/username/go-image-upload/internal/config"
	"github.com/username/go-image-upload/internal/handlers"
	"github.com/username/go-image-upload/internal/services"
)

func main() {
	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Initialize Services
	storageService, err := services.NewStorageService(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize storage service: %v", err)
	}

	imageService := services.NewImageService()

	// 3. Initialize Handlers
	imageHandler := handlers.NewImageHandler(storageService, imageService)

	// 4. Setup Gin
	router := gin.Default()

	// 5. Serving Static Files (Concept: Simple file retrieval)
	// This allows users to view uploaded files at http://localhost:8080/uploads/...
	router.Static("/uploads", cfg.UploadDir)

	// Max upload size middleware
	router.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, cfg.MaxUploadSize)
		c.Next()
	})

	// 6. Define Routes
	api := router.Group("/api/v1")
	{
		api.POST("/upload", imageHandler.Upload)
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
	}

	// 7. Start Server with Graceful Shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		fmt.Printf("Server starting on port %s...\n", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}
