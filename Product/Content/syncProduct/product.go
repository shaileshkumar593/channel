package syncProduct

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"swallow-channel/Product/Content/common/createResponse"
	"swallow-channel/Product/transport/request"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/utils"
)

func SyncProductsToTrip(c *gin.Context) {
	logger, _ := c.MustGet("logger").(*zap.Logger)

	// Retrieve the unmarshalled NotifyRequest struct from the context
	syncReq, exists := c.Get("productPayload")
	if !exists {
		logger.Error("productPayload not found in context")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "productPayload not found in context"})
		return
	}

	// Type assertion to []request.ProductPayload
	reqPayload, ok := syncReq.([]request.ProductPayload)
	if !ok {
		logger.Error("Failed to assert reqPayload type")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	var productResp createResponse.SwallowContentResponse
	productResp.Message = "product"

	creds, err := config.GetChannelCreds(config.AccountID)
	if err != nil {
		utils.RespondWithError(c, "1154", err.Error(), logger)
	}

	for _, payload := range reqPayload {
		var requiredPayload Product

		// Convert payload to JSON first
		payloadBytes, err := json.Marshal(payload)
		if err != nil {
			logger.Error("Error marshalling product payload", zap.Error(err))
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
			return
		}

		// Unmarshal into requiredPayload
		if err := json.Unmarshal(payloadBytes, &requiredPayload); err != nil {
			logger.Error("Error unmarshalling payload", zap.Error(err))
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Invalid request format"})
			return
		}

		// Encrypt the response body
		encBody, err := encryption.EncryptOutgoingBody(c, requiredPayload, creds)
		if err != nil {
			logger.Error("Error encrypting body", zap.Error(err))
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Create the final response
		finalResponse := createResponse.MakeSyncResponse(c, encBody)

		// Send the final response
		status := createResponse.SendContentSyncRequestToTrip(productResp.Message, finalResponse, logger)

		// If status is true, set ContentSyncStatus fields
		if status {
			productResp.Status = append(productResp.Status, createResponse.ContentSyncStatus{
				SupplierProductId: payload.SupplierProductId,
				SyncStatus:        "Sync",
			})
			c.JSON(http.StatusOK, productResp)
		}
	}
}
