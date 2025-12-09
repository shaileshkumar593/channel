package inventory

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"swallow-channel/Product/Order/common/createResponse"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/utils"
)

func SyncInventory(c *gin.Context) {
	logger, _ := c.MustGet("logger").(*zap.Logger)

	logger.Info("Request received in SyncInventory")
	serviceName := "DateInventoryModify"

	// Retrieve the unmarshalled NotifyRequest struct from the context
	inventorySyncBody, exists := c.Get("inventorySyncBody")
	if !exists {
		logger.Error("inventorySyncBody not found in context")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "SyncPriceInventories not found in context"})
		return
	}

	// Type assertion to SyncPriceInventories
	inventorySync, ok := inventorySyncBody.([]SyncInventoryBody)
	if !ok {
		logger.Error("Failed to assert SyncPriceInventories type")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	url := config.InventoryNotifyURL

	creds, err := config.GetChannelCreds(config.AccountID)
	if err != nil {
		utils.RespondWithError(c, "1154", err.Error(), logger)
	}

	for _, eachInventory := range inventorySync {
		logger.Info("inventory", zap.Any("inventory", eachInventory))
		// Encrypt the outgoing body
		encBody, err := encryption.EncryptOutgoingBody(c, eachInventory, creds)
		if err != nil {
			logger.Error("Error encrypting body", zap.Error(err))
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Create and send the final imageResponse
		finalResponse := createResponse.MakeNotifyResponse(c, serviceName, encBody)

		createResponse.SendFinalResponse(c, url, finalResponse, logger)
	}

}
