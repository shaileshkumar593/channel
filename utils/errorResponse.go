package utils

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"swallow-channel/Product/transport/response"
)

// RespondWithError sends a structured error response.
func RespondWithError(c *gin.Context, resultCode, resultMessage string, log *zap.Logger) {
	log.Error("Sending error response", zap.String("code", resultCode), zap.String("message", resultMessage))
	c.AbortWithStatusJSON(http.StatusOK, response.TripErrorResponse{
		Header: response.ResultHeader{
			ResultCode:    resultCode,
			ResultMessage: resultMessage,
		},
	})
}
