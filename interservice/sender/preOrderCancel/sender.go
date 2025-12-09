package preOrderCancel

import (
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"strings"
	"swallow-channel/Product/Order/PreOrderCancellation/preOrderCancelResponse"
	"swallow-channel/Product/Order/swallowResponse/preCancelResponse"
	"swallow-channel/config"
	"swallow-channel/utils"
	"time"
)

// SendCancelPreOrderRequest forwards a pre-order cancellation request to Swallow service with retries and optimized error handling.
func SendCancelPreOrderRequest(c *gin.Context, data any) {
	logger, exists := c.Get("logger")
	if !exists {
		logger = zap.NewNop()
	}
	log := logger.(*zap.Logger)

	log.Info("Request received in SendCancelPreOrderRequest")

	// Marshal request data
	requestBody, err := json.Marshal(data)
	if err != nil {
		log.Error("Failed to marshal request data", zap.Error(err))
		utils.RespondWithError(c, "2110", err.Error(), log)
		return
	}

	// Set request context
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	swallowURL := config.SwallowUrl + "/v1/ggt/order"

	// Perform request with retry logic
	respBody, statusCode := utils.SendWithRetry(ctx, swallowURL, requestBody, log)
	log.Info("PreOrderCancel RespBody", zap.String("response from swallow", string(respBody)), zap.Int("statusCode", statusCode))

	// Parse response
	var cancelResp preCancelResponse.SwallowPreCancelResponse
	if len(respBody) > 0 {
		if err := json.Unmarshal(respBody, &cancelResp); err != nil {
			log.Error("Failed to parse Swallow service response", zap.Error(err))
			utils.RespondWithError(c, "2111", err.Error(), log)
			return
		}
	}
	x := len(cancelResp.Body.OrderVariants)
	log.Info("len(cancelResp.Body.Order.OrderVariants)", zap.Int("x", x))
	// Construct the PreOrderCancel response based on the result
	cancelResponse := buildPreOrderCancelResponse(cancelResp, statusCode, log)

	// Return the constructed response
	c.JSON(statusCode, cancelResponse)
}

// buildPreOrderCancelResponse constructs a standardized response based on Swallow's response.
func buildPreOrderCancelResponse(swallowResp preCancelResponse.SwallowPreCancelResponse, statusCode int, log *zap.Logger) preOrderCancelResponse.PreOrderCancel {
	cancelResponse := preOrderCancelResponse.PreOrderCancel{
		Header: preOrderCancelResponse.ResponseHeader{},
	}

	status := swallowResp.Body.OrderVariants[0].OrderVariantStatusTypeCode
	errorMessage := swallowResp.Body.ErrorMessage

	if errorMessage == "" {
		cancelResponse.Header.ResultCode = "0000"
		cancelResponse.Header.ResultMessage = "Operation Successful"
	} else if strings.Contains(errorMessage, "no order waiting list") {
		cancelResponse.Header.ResultCode = "0000"
		cancelResponse.Header.ResultMessage = "Operation Successful"
	} else if strings.EqualFold(status, "CANCELED") {
		cancelResponse.Header.ResultCode = "0000"
		cancelResponse.Header.ResultMessage = "Operation Successful"
	} else if statusCode == http.StatusOK {
		cancelResponse.Header.ResultCode = "0000"
		cancelResponse.Header.ResultMessage = "Operation Successful"
	}

	log.Info("preOrder cancel result message", zap.String("message", errorMessage))
	log.Info("Built PreOrderCancel response", zap.Any("cancelResponse", cancelResponse))

	return cancelResponse
}
