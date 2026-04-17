package services

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"io"

	"github.com/disintegration/imaging"
)

type ImageService struct{}

func NewImageService() *ImageService {
	return &ImageService{}
}

// ProcessImage resizes and compresses an image
func (s *ImageService) ProcessImage(input io.Reader, width int, quality int) (io.Reader, string, error) {
	// Decode image
	src, err := imaging.Decode(input)
	if err != nil {
		return nil, "", fmt.Errorf("failed to decode image: %v", err)
	}

	// Resize image
	// imaging.Fit scales the image to fit within the specified dimensions while maintaining aspect ratio
	dst := imaging.Resize(src, width, 0, imaging.Lanczos)

	// Compress and encode to JPEG
	buf := new(bytes.Buffer)
	err = jpeg.Encode(buf, dst, &jpeg.Options{Quality: quality})
	if err != nil {
		return nil, "", fmt.Errorf("failed to encode image: %v", err)
	}

	return buf, "image/jpeg", nil
}

// GetImageFormat returns the format of the image
func (s *ImageService) GetImageFormat(input io.Reader) (string, error) {
	_, format, err := image.DecodeConfig(input)
	return format, err
}
