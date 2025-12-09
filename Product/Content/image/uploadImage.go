package image

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"swallow-channel/Product/Content/common/createResponse"
	"swallow-channel/Product/transport/request"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/utils"
)

func SyncImageToTrip(c *gin.Context) {
	logger, _ := c.MustGet("logger").(*zap.Logger)

	// Retrieve the unmarshalled ImagePayload slice from the context
	imagePayload, exists := c.Get("imagePayload")
	if !exists {
		logger.Error("imagePayload not found in context")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "imagePayload not found in context"})
		return
	}

	// Type assertion to []request.ImagePayload
	requestData, ok := imagePayload.([]request.ImagePayload)
	if !ok {
		logger.Error("Failed to assert imagePayload type")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	creds, err := config.GetChannelCreds(config.AccountID)
	if err != nil {
		utils.RespondWithError(c, "1154", err.Error(), logger)
	}

	var responseToSwallow []request.ImagePayload

	// Process each payload and access URL
	for _, payload := range requestData {
		if payload.Url == "" {
			logger.Warn("Skipping payload with empty URL", zap.Int64("ProductId", payload.ProductId))
			continue
		}

		logger.Info("Processing image for ProductId", zap.Int64("ProductId", payload.ProductId))
		logger.Info("Url", zap.String("Url", payload.Url))

		// Encrypt the image URL
		encBody, err := encryption.EncryptOutgoingBody(c, payload.Url, creds)
		if err != nil {
			logger.Error("Error encrypting body", zap.Error(err))
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Encryption failed"})
			return
		}

		// Create the final response
		finalResponse := createResponse.MakeSyncResponse(c, encBody)

		// Send the final response
		imgId := createResponse.SendImageSyncRequestToTrip(finalResponse, logger)

		// Check if the updated payload has a valid ImageId before appending
		if imgId != "" {
			payload.ImageId = imgId
			responseToSwallow = append(responseToSwallow, payload)
		} else {
			logger.Warn("Empty ImageId received, skipping payload append", zap.Int64("ProductId", payload.ProductId))
		}
	}

	// Send back the final array of payloads
	c.JSON(http.StatusOK, gin.H{"synced_payloads": responseToSwallow})
}
