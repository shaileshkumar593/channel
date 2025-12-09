package price

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"swallow-channel/Product/Order/common/createResponse"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/utils"
)

func SyncPrice(c *gin.Context) {
	logger, _ := c.MustGet("logger").(*zap.Logger)

	logger.Info("Request received in SyncPrice")

	serviceName := "DatePriceModify"
	url := config.InventoryNotifyURL

	// Retrieve the unmarshalled NotifyRequest struct from the context
	priceSyncBody, exists := c.Get("priceSyncBody")
	if !exists {
		logger.Error("priceSyncBody not found in context")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "priceSyncBody not found in context"})
		return
	}

	// Type assertion to SyncPriceInventories
	priceSync, ok := priceSyncBody.([]PriceBody)
	if !ok {
		logger.Error("Failed to assert SyncPriceInventories type")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	creds, err := config.GetChannelCreds(config.AccountID)
	if err != nil {
		utils.RespondWithError(c, "1154", err.Error(), logger)
	}

	for _, priceBody := range priceSync {

		logger.Info("SyncPrice body", zap.Any("priceBody", priceBody))

		// Encrypt the outgoing body
		encBody, err := encryption.EncryptOutgoingBody(c, priceBody, creds)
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
