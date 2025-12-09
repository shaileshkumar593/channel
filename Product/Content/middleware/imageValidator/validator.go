package imageValidator

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"image"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

// ValidatorMiddleware validates the uploaded image according to the specified requirements
func ValidatorMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, _, err := c.Request.FormFile("file")
		if err != nil {
			logger.Error("Failed to retrieve file", zap.Error(err))
			c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
			c.Abort()
			return
		}
		defer file.Close()

		// Validate image format
		format, err := validateImageFormat(file)
		if err != nil {
			logger.Error("Invalid image format", zap.Error(err))
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		// Validate image size
		size, err := validateImageSize(file)
		if err != nil {
			logger.Error("Invalid image size", zap.Error(err))
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		// Validate image dimensions
		width, height, err := validateImageDimensions(file)
		if err != nil {
			logger.Error("Invalid image dimensions", zap.Error(err))
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		// Reset file reader
		file.Seek(0, io.SeekStart)

		// Validate image clarity and other requirements (stubbed for example purposes)
		if err := validateImageContent(file); err != nil {
			logger.Error("Invalid image content", zap.Error(err))
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		logger.Info("Image validation passed",
			zap.String("format", format),
			zap.Int64("size", size),
			zap.Int("width", width),
			zap.Int("height", height),
		)

		c.Next()
	}
}

func validateImageFormat(file multipart.File) (string, error) {
	buffer := make([]byte, 512)
	_, err := file.Read(buffer)
	if err != nil {
		return "", err
	}

	contentType := http.DetectContentType(buffer)
	if contentType != "image/jpeg" && contentType != "image/png" {
		return "", fmt.Errorf("unsupported image format: %s", contentType)
	}

	return strings.TrimPrefix(contentType, "image/"), nil
}

func validateImageSize(file multipart.File) (int64, error) {
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return 0, fmt.Errorf("failed to read file: %v", err)
	}

	// Reset file reader after reading
	file.Seek(0, io.SeekStart)

	// Check the size of the file by reading it into a buffer
	size := int64(n)
	if size > 4*1024*1024 {
		return 0, fmt.Errorf("image size exceeds 4MB")
	}

	return size, nil
}
func validateImageDimensions(file multipart.File) (int, int, error) {
	img, _, err := image.Decode(file)
	if err != nil {
		return 0, 0, err
	}

	width := img.Bounds().Dx()
	height := img.Bounds().Dy()

	if width < 700 || height < 394 {
		return 0, 0, fmt.Errorf("image dimensions too small: %dx%d", width, height)
	}

	return width, height, nil
}

func validateImageContent(file multipart.File) error {
	// Placeholder for actual content validation logic
	// e.g., checking for clarity, logos, watermarks, etc.
	return nil
}
