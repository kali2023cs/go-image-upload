package handlers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/username/go-image-upload/internal/services"
	"github.com/username/go-image-upload/internal/utils"
)

type ImageHandler struct {
	storageService *services.StorageService
	imageService   *services.ImageService
}

func NewImageHandler(storage *services.StorageService, image *services.ImageService) *ImageHandler {
	return &ImageHandler{
		storageService: storage,
		imageService:   image,
	}
}

// Upload handles the HTTP multipart upload
func (h *ImageHandler) Upload(c *gin.Context) {
	// 1. Get file from form
	file, err := c.FormFile("file")
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, false, "No file uploaded", nil, err.Error())
		return
	}

	// 2. File Validation (Type)
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		utils.JSONResponse(c, http.StatusBadRequest, false, "Invalid file type. Only JPG, PNG, and WebP are allowed", nil, nil)
		return
	}

	// 3. File Validation (Size)
	// We handle this via middleware but can also check here
	if file.Size > 5<<20 { // 5MB limit
		utils.JSONResponse(c, http.StatusBadRequest, false, "File is too large. Max size is 5MB", nil, nil)
		return
	}

	// 4. Open file for processing
	src, err := file.Open()
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, false, "Failed to open file", nil, err.Error())
		return
	}
	defer src.Close()

	// 5. Image Processing (Resize & Compress)
	// As requested: "resize and compress full"
	processedBody, _, err := h.imageService.ProcessImage(src, 1200, 85)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, false, "Image processing failed", nil, err.Error())
		return
	}

	// 6. Save to Local Storage
	newFilename := fmt.Sprintf("%s.jpg", uuid.New().String())
	_, err = h.storageService.SaveFile(newFilename, processedBody)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, false, "Failed to save file locally", nil, err.Error())
		return
	}

	// 7. Return success with retrieval URL
	fileURL := h.storageService.GetFileURL(c.Request.Host, newFilename)
	utils.JSONResponse(c, http.StatusOK, true, "File uploaded and processed successfully", gin.H{
		"filename":     newFilename,
		"original_name": file.Filename,
		"url":          fileURL,
		"size":         file.Size,
	}, nil)
}
