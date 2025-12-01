package helpers

import (
	"fmt"
	"mime/multipart"
	"net/http"
)

// Helper function to validate image file (updated to work with single file)
func ValidateImageFile(file *multipart.FileHeader) error {
	// Check file size (max 5MB)
	maxSize := int64(5 * 1024 * 1024)
	if file.Size > maxSize {
		return fmt.Errorf("file size exceeds 5MB limit")
	}

	// Check file type
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/webp": true,
	}

	// Open file to check content type
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file")
	}
	defer src.Close()

	// Read first 512 bytes to detect content type
	buffer := make([]byte, 512)
	_, err = src.Read(buffer)
	if err != nil {
		return fmt.Errorf("failed to read file")
	}

	contentType := http.DetectContentType(buffer)
	if !allowedTypes[contentType] {
		return fmt.Errorf("invalid file type. Only JPEG, JPG, PNG, and WebP are allowed")
	}

	return nil
}
