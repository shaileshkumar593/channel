package errorHandler

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
)

// CustomError represents the structure of the custom error response
type CustomError struct {
	HTTPCode    int    `json:"-"`
	Code        string `json:"code"`
	Message     string `json:"message"`
	Description string `json:"description"`
}

// As per trip documentation

// Error codes mapping
var errorCodes = map[int]map[string]CustomError{
	http.StatusOK: {
		"0000": {HTTPCode: http.StatusOK, Code: "0000", Message: "success", Description: "Operation successful"},
	},
	http.StatusBadRequest: {
		"0001": {HTTPCode: http.StatusBadRequest, Code: "0001", Message: "Fail to parse request payload", Description: "Message parsing failed"},
		"0005": {HTTPCode: http.StatusBadRequest, Code: "0005", Message: "Invalid data parameter", Description: "Invalid parameter"},
		"0101": {HTTPCode: http.StatusBadRequest, Code: "0101", Message: "Number of uploaded images exceeds the limit", Description: "Number of uploaded images exceeds the limit"},
		"0102": {HTTPCode: http.StatusBadRequest, Code: "0102", Message: "Fail to download image", Description: "Fail to download image"},
		"0103": {HTTPCode: http.StatusBadRequest, Code: "0103", Message: "Fail to upload image", Description: "Fail to upload image"},
	},
	http.StatusUnauthorized: {
		"0002": {HTTPCode: http.StatusUnauthorized, Code: "0002", Message: "Invalid sign", Description: "The sign is invalid"},
		"0003": {HTTPCode: http.StatusUnauthorized, Code: "0003", Message: "Invalid header parameter", Description: "Invalid parameters in the header"},
	},
	http.StatusTooManyRequests: {
		"0004": {HTTPCode: http.StatusTooManyRequests, Code: "0004", Message: "Request frequency too high", Description: "API rate limit"},
	},
	http.StatusInternalServerError: {
		"0006": {HTTPCode: http.StatusInternalServerError, Code: "0006", Message: "System error", Description: "System error"},
	},
}

// ErrorHandlerMiddleware intercepts responses and applies custom error handling
func ErrorHandlerMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Retrieve the status code from the context
		statusCode := c.Writer.Status()

		// Assuming we store the custom error code in the context
		customCode := c.GetString("customCode")

		if customErrors, exists := errorCodes[statusCode]; exists {
			if customError, found := customErrors[customCode]; found {
				logger.Error("Request failed",
					zap.Int("status_code", statusCode),
					zap.String("code", customError.Code),
					zap.String("message", customError.Message),
					zap.String("description", customError.Description),
				)
				c.JSON(statusCode, customError)
				c.Abort()
				return
			}
		}

		// If no custom error is found, use a generic error response
		if statusCode != http.StatusOK {
			genericError := CustomError{
				HTTPCode:    statusCode,
				Code:        "9999",
				Message:     "Unknown error",
				Description: "An unknown error occurred",
			}
			logger.Error("Request failed with unknown error",
				zap.Int("status_code", statusCode),
				zap.String("code", genericError.Code),
				zap.String("message", genericError.Message),
				zap.String("description", genericError.Description),
			)
			c.JSON(statusCode, genericError)
			c.Abort()
		}
	}
}
