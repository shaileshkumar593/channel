package imageValidator

import (
	"fmt"
	vips "github.com/davidbyttow/govips/v2/vips"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ConvertImageMiddleware processes image conversion using govips
func ConvertImageMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, header, err := c.Request.FormFile("file")
		if err != nil {
			logger.Error("Failed to retrieve file", zap.Error(err))
			c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
			c.Abort()
			return
		}
		defer file.Close()

		// Save temp file
		tempFile, err := saveTempFile(file, header.Filename)
		if err != nil {
			logger.Error("Failed to save temp file", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process file"})
			c.Abort()
			return
		}
		defer os.Remove(tempFile) // Cleanup temp file after response

		// Convert Image
		outputPath, err := convertImage(tempFile, header.Filename)
		if err != nil {
			logger.Error("Failed to convert image", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to convert image"})
			c.Abort()
			return
		}

		logger.Info("Image converted successfully", zap.String("path", outputPath))

		// Serve converted image
		c.File(outputPath)
	}
}

// Save uploaded file to temp storage
func saveTempFile(file multipart.File, filename string) (string, error) {
	tempFile, err := os.CreateTemp("", "upload-*"+filepath.Ext(filename))
	if err != nil {
		return "", err
	}
	defer tempFile.Close()

	if _, err := io.Copy(tempFile, file); err != nil {
		return "", err
	}

	return tempFile.Name(), nil
}

func convertImage(inputPath, originalFilename string) (string, error) {
	vips.Startup(nil) // Initialize govips
	defer vips.Shutdown()

	// Read image from file
	img, err := vips.NewImageFromFile(inputPath)
	if err != nil {
		return "", fmt.Errorf("failed to open image: %w", err)
	}
	defer img.Close()

	// Get dimensions
	width, height := img.Width(), img.Height()

	// Ensure minimum size (resize only if needed)
	if width < 700 || height < 394 {
		// Preserve aspect ratio
		if width > height {

		} else {

		}

	}

	// Convert to JPEG
	outputPath := strings.TrimSuffix(inputPath, filepath.Ext(originalFilename)) + ".jpg"
	options := vips.JpegExportParams{
		Quality: 90,
	}

	exported, _, err := img.ExportJpeg(&options)
	if err != nil {
		return "", fmt.Errorf("failed to export image: %w", err)
	}

	// Write the converted image to disk
	err = os.WriteFile(outputPath, exported, 0644)
	if err != nil {
		return "", fmt.Errorf("failed to save converted image: %w", err)
	}

	return outputPath, nil
}
