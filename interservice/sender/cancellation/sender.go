package cancellation

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strings"
	"swallow-channel/Product/Order/OrderCancellation/orderCancelResponse"
	"swallow-channel/Product/Order/common/swallowResponse/cancel"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/utils"
	"time"
)

// SendCancellationRequest forwards a cancellation request to Swallow service.
func SendCancellationRequest(c *gin.Context, data any) {
	logger, exists := c.Get("logger")
	if !exists {
		logger = zap.NewNop()
	}
	log := logger.(*zap.Logger)

	log.Info("Request received in SendCancellationRequest")

	// Marshal request data
	requestBody, err := json.Marshal(data)
	if err != nil {
		log.Error("Failed to marshal request data", zap.Error(err))
		utils.RespondWithError(c, "2110", err.Error(), log)
		return
	}

	// Set request context
	ctx, cancellation := context.WithTimeout(c.Request.Context(), 120*time.Second)
	defer cancellation()

	swallowURL := config.SwallowUrl + "/v1/ggt/order"

	// Perform request with retry logic
	respBody, statusCode := utils.SendWithRetry(ctx, swallowURL, requestBody, log)

	log.Info("Swallow service response", zap.ByteString("response", respBody), zap.Int("statusCode", statusCode))

	// Parse response
	var cancelResp cancel.SwallowCancelResponse
	if err := json.Unmarshal(respBody, &cancelResp); err != nil {
		log.Error("Failed to parse Swallow service response", zap.Error(err))
		utils.RespondWithError(c, "2105", err.Error(), log)
		return
	}

	log.Info("Cancellation response received from Swallow", zap.Any("cancellation response", cancelResp))

	// Process response
	if cancelResp.Body.CancelStatusCode == "FAIL" {
		log.Error("Cancellation failed", zap.String("errorCode", cancelResp.Body.ErrorCode), zap.String("errorMessage", cancelResp.Body.ErrorMessage))
		utils.RespondWithError(c, cancelResp.Body.ErrorCode, cancelResp.Body.ErrorMessage, log)
		return
	}

	// Map response to structured OrderCancellationResponse
	cancelResponse := MapToCancelResponse(c, cancelResp, log)

	if cancelResponse != nil {
		log.Info("Cancellation Response before encryption", zap.Any("CancelOrderResponse", cancelResponse))
		encryption.EncryptResponseBody(c, cancelResponse, log)
	}

}

// MapToCancelResponse converts SwallowCancelResponse into OrderCancellationResponse.
func MapToCancelResponse(c *gin.Context, cancelResp cancel.SwallowCancelResponse, logger *zap.Logger) *orderCancelResponse.OrderCancellationResponse {
	header := orderCancelResponse.ResponseHeader{
		ResultCode:    "0000",
		ResultMessage: "Operation Successful",
	}
	supplierConfirmType := 2

	// Handle failure cases based on errorCode or cancelStatusCode
	if cancelResp.Body.CancelStatusCode == "FAIL" || cancelResp.Body.ErrorMessage != "" {
		errorMessage := cancelResp.Body.ErrorMessage

		switch {
		case strings.Contains(errorMessage, "no document exist with orderId"):
			header.ResultCode = "2001"
			header.ResultMessage = "The order number does not exist"
			utils.RespondWithError(c, header.ResultCode, header.ResultMessage, logger)
			return nil
		case strings.Contains(errorMessage, "orderVariantStatusTypeCode USED"):
			header.ResultCode = "2002"
			header.ResultMessage = "The order has been used"
			utils.RespondWithError(c, header.ResultCode, header.ResultMessage, logger)
			return nil
		case strings.Contains(errorMessage, "not match with order quantity"):
			header.ResultCode = "2004"
			header.ResultMessage = fmt.Sprintf("Cancellation failed: %s", errorMessage)
			utils.RespondWithError(c, header.ResultCode, header.ResultMessage, logger)
			return nil
		case strings.Contains(errorMessage, "no such order"):
			header.ResultCode = "2110"
			header.ResultMessage = fmt.Sprintf("Cancellation failed: %s", errorMessage)
			utils.RespondWithError(c, header.ResultCode, header.ResultMessage, logger)
			return nil
		}
	}

	if cancelResp.Body.CancelStatusCode == "ADMIN" || cancelResp.Body.CancelStatusCode == "DIRECT" {
		if strings.Contains(cancelResp.Body.ErrorMessage, "orderVariantStatusTypeCode CANCELED") {
			supplierConfirmType = 1
			header.ResultCode = "0000"
			header.ResultMessage = "The order has already been cancelled"
		}
		if strings.Contains(cancelResp.Body.ErrorMessage, "orderVariantStatusTypeCode CANCELING") {
			supplierConfirmType = 1
			header.ResultCode = "0000"
			header.ResultMessage = "The order cancellation in progress or waiting for admin approval"
		}

	}
	cancelResponse := &orderCancelResponse.OrderCancellationResponse{
		Header: header,
		Body: orderCancelResponse.OrderCancellationResponseBody{
			SupplierConfirmType: supplierConfirmType,
			Items:               []orderCancelResponse.CancellationResponseItem{},
		},
	}

	logger.Info("Mapped cancellation response", zap.Any("response", cancelResponse))

	return cancelResponse
}
