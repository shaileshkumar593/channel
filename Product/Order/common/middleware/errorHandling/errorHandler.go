package errorHandling

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"swallow-channel/Product/transport/response"
)

// OrderErrorHandlerMiddleware intercepts responses for the Order API and applies custom error handling
func OrderErrorHandlerMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Retrieve the status code from the context
		statusCode := c.Writer.Status()

		// Assuming we store a custom error code in the context if an error occurred
		customCode := c.GetString("customCode")

		// Find the matching custom error based on HTTP status and custom code
		if customError, exists := response.SupplierReturnCodeMap[customCode]; exists {
			logger.Error("Order processing failed",
				zap.Int("status_code", statusCode),
				zap.String("result_code", customError.ResultCode),
				zap.String("message", customError.ResultMessage),
				zap.String("description", customError.Description),
			)
			c.JSON(statusCode, gin.H{
				"resultCode":    customError.ResultCode,
				"resultMessage": customError.ResultMessage,
				"description":   customError.Description,
			})
			c.Abort()
			return
		}

		// Default case if no custom error code is found
		if statusCode != http.StatusOK {
			// Create a generic error response
			genericError := response.ReturnCodeInfo{
				ResultCode:    "9999",
				ResultMessage: "Unknown error",
				Description:   "An unknown error occurred during order processing",
			}

			// Log and return the generic error response
			logger.Error("Order processing failed with unknown error",
				zap.Int("status_code", statusCode),
				zap.String("result_code", genericError.ResultCode),
				zap.String("message", genericError.ResultMessage),
				zap.String("description", genericError.Description),
			)
			c.JSON(statusCode, gin.H{
				"resultCode":    genericError.ResultCode,
				"resultMessage": genericError.ResultMessage,
				"description":   genericError.Description,
			})
			c.Abort()
		}
	}
}
