package order

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"swallow-channel/Product/Order/preOrderCreation/preOrderResponse"
	"swallow-channel/Product/Order/swallowResponse/createOrderResponse"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// SendOrderRequestToSwallow handles the request forwarding to Swallow service with retries and error handling.
func SendOrderRequestToSwallow(c *gin.Context, data any) {
	logger, exists := c.Get("logger")
	if !exists {
		logger = zap.NewNop()
	}
	log := logger.(*zap.Logger)

	log.Info("Request received in SendOrderRequestToSwallow")

	// Marshal request data
	requestBody, err := json.Marshal(data)
	if err != nil {
		log.Error("Failed to marshal request data", zap.Error(err))
		utils.RespondWithError(c, "1151", err.Error(), log)
		return
	}

	// Set request context with timeout
	ctx, cancel := context.WithTimeout(c.Request.Context(), 120*time.Second)
	defer cancel()

	swallowURL := config.SwallowUrl + "/v1/ggt/order"

	// Execute HTTP call with retry
	respBody, _ := utils.SendWithRetry(ctx, swallowURL, requestBody, log)

	// Unmarshal into typed struct
	var swallowResp createOrderResponse.SwallowOrderResponse
	if err := json.Unmarshal(respBody, &swallowResp); err != nil {
		log.Error("Failed to parse Swallow service response", zap.Error(err))
		utils.RespondWithError(c, "1152", err.Error(), log)
		return
	}

	log.Info("Parsed Swallow response", zap.Any("swallowResponse", swallowResp))

	// Map to PreOrderResponse using full struct
	preOrderResp, err := MapToPreOrderResponse(swallowResp, log)
	if err != nil {
		log.Error("Failed to map Swallow response to PreOrderResponse", zap.Error(err))
		utils.RespondWithError(c, "1153", err.Error(), log)
		return
	}

	log.Info("CreatePreOrder Response before encryption", zap.Any("preOrderResp", preOrderResp))

	// Encrypt and respond
	encryption.EncryptResponseBody(c, preOrderResp, log)
}

func MapToPreOrderResponse(resp createOrderResponse.SwallowOrderResponse, logger *zap.Logger) (*preOrderResponse.PreOrderResponse, error) {
	body := resp.Body
	order := body.Order

	header := preOrderResponse.ResponseHeader{
		ResultCode:    "0000",
		ResultMessage: "Operation Successful",
	}

	// Handle error case
	if body.ErrorCode != "" {
		if strings.Contains(body.ErrorMessage, "order already exists") {
			header.ResultCode = "0000"
			header.ResultMessage = "Operation Succeeded"
		} else {
			header.ResultCode = "1101"
			header.ResultMessage = body.ErrorMessage
		}
		return &preOrderResponse.PreOrderResponse{Header: header}, nil
	}

	orderResp := &preOrderResponse.PreOrderResponse{
		Header: header,
		Body: preOrderResponse.ResponseBody{
			OtaOrderID:      order.PartnerOrderID,
			SupplierOrderID: fmt.Sprintf("%d", order.OrderID),
			Items:           []preOrderResponse.ResponseItem{},
		},
	}

	// Validate PLU map
	pluMap := body.PLU
	if pluMap == nil || len(pluMap) == 0 {
		logger.Error("Missing or empty PLU map in response")
		return nil, fmt.Errorf("missing or empty PLU map")
	}

	for _, variant := range order.SelectVariants {
		constructedPLU := fmt.Sprintf("%d|%d|%d|%s|%s",
			variant.ProductID,
			variant.ProductVersion,
			variant.VariantID,
			variant.Date,
			variant.Time,
		)

		var matchedKey string
		matchFound := false
		for k, v := range pluMap {
			if v == constructedPLU {
				matchedKey = k
				matchFound = true
				break
			}
		}

		if !matchFound {
			logger.Warn("No PLU match found for constructed PLU", zap.String("constructedPLU", constructedPLU))
			continue
		}

		orderResp.Body.Items = append(orderResp.Body.Items, preOrderResponse.ResponseItem{
			PLU: matchedKey,
		})
	}

	logger.Info("Successfully mapped response to PreOrderResponse", zap.Any("preOrderResp", orderResp))
	return orderResp, nil
}

// AccessSelectVariantsFields logs details of selectVariants
func AccessSelectVariantsFields(processedData map[string]interface{}, logger *zap.Logger) {
	selectVariants, ok := processedData["selectVariants"].([]interface{})
	if !ok {
		logger.Error("selectVariants is not in the expected format")
		return
	}

	for _, variant := range selectVariants {
		variantMap, ok := variant.(map[string]interface{})
		if !ok {
			logger.Warn("A selectVariant is not in the expected format")
			continue
		}

		logger.Info("SelectVariant Details",
			zap.Any("productId", variantMap["productId"]),
			zap.Any("productVersion", variantMap["productVersion"]),
			zap.Any("variantId", variantMap["variantId"]),
			zap.Any("date", variantMap["date"]),
			zap.Any("quantity", variantMap["quantity"]),
		)
	}
}
