package balance

import (
	"bytes"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"io"
	"net/http"
	"swallow-channel/Product/Order/Balance/balanceResponse"
	"swallow-channel/config"
)

func SendRequestToOdooDB(c *gin.Context, data any) {
	logger, _ := c.MustGet("logger").(*zap.Logger)
	// Make call to Odoo DB directly

	// Forward to Swallow service
	swallowURL := config.SwallowUrl + "/v1/ggt/order"
	requestBody, err := json.Marshal(data)
	if err != nil {
		logger.Error("Failed to marshal request data", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to prepare request payload", "details": err.Error()})
		return
	}

	resp, err := http.Post(swallowURL, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		logger.Error("Failed to call swallow_app", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to call swallow_app", "details": err.Error()})
		return
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Error("Failed to read swallow_app response", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read response from swallow_app", "details": err.Error()})
		return
	}

	// Parse the response into a generic structure
	var response interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		logger.Error("Failed to parse swallow_app response", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid response format from swallow_app", "details": err.Error()})
		return
	}

	// Process the response
	processedData := ProcessBalanceResponse(response, logger)
	if processedData == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process response from swallow_app"})
		return
	}

	// Determine success or failure and map the response
	isSuccess := resp.StatusCode == http.StatusOK
	resultMessage := "Order processed successfully"
	if !isSuccess {
		resultMessage = "Order processing failed"
	}

	preOrderResp, err := MapToBalanceResponse(processedData, logger, isSuccess, resultMessage)
	if err != nil {
		logger.Error("Failed to map response", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to map response", "details": err.Error()})
		return
	}

	// Respond with the mapped PreOrderResponse
	c.JSON(resp.StatusCode, preOrderResp)
}

func ProcessBalanceResponse(response interface{}, logger *zap.Logger) map[string]interface{} {
	return nil
}

func MapToBalanceResponse(processedData interface{}, logger *zap.Logger, isSuccess bool, resultMessage string) (*balanceResponse.AccountBalanceInfo, error) {
	return nil, nil
}
