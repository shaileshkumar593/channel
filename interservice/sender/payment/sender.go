package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strconv"
	"strings"
	"swallow-channel/Product/Order/PreOrderPayment/prePaymentResponse"
	"swallow-channel/Product/Order/common/swallowResponse/payment"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/utils"
	"time"
)

// SendPaymentRequest forwards a payment request to Swallow service with retries and optimized error handling.
func SendPaymentRequest(c *gin.Context, data any) {
	logger, exists := c.Get("logger")
	if !exists {
		logger = zap.NewNop()
	}
	log := logger.(*zap.Logger)

	log.Info("Request received in SendPaymentRequest")

	// Marshal request data
	requestBody, err := json.Marshal(data)
	if err != nil {
		log.Error("Failed to marshal request data", zap.Error(err))
		utils.RespondWithError(c, "1131", err.Error(), log)
		return
	}

	// Set request context
	ctx, cancel := context.WithTimeout(c.Request.Context(), 120*time.Second)
	defer cancel()

	swallowURL := config.SwallowUrl + "/v1/ggt/order"

	// Perform request with retry logic
	respBody, _ := utils.Send(ctx, swallowURL, requestBody, log)

	log.Info("Response from trip successfully received in SendPaymentRequest", zap.String("responseBody", string(respBody)))
	// Parse response
	var paymentResponse payment.SwallowPrePaymentResponse
	if err := json.Unmarshal(respBody, &paymentResponse); err != nil {
		log.Error("Failed to parse Swallow service response", zap.Error(err))
		utils.RespondWithError(c, "1132", err.Error(), log)
		return
	}

	log.Info("paymentResponse", zap.Any("paymentResponse", paymentResponse))

	// Determine success or failure
	searchStr := strings.ToLower("no order waiting list matching the requested order number")
	found := strings.Contains(strings.ToLower(paymentResponse.Body.DuplicateMessage), searchStr)
	isSuccess := found || paymentResponse.Body.ErrorMessage == ""
	resultMessage := "Operation Successful"

	if isSuccess {
		// Process successful response
		processedData := ProcessSwallowPaymentResponse(paymentResponse, log)
		if processedData == nil {
			log.Error("Failed to process response from Swallow service")
			utils.RespondWithError(c, "1150", "Failed to process response from Swallow", log)
			return
		}

		prePayResponse, err := MapToPrePaymentResponse(processedData, log, isSuccess, resultMessage)
		if err != nil {
			log.Error("Failed to map response", zap.Error(err))
			utils.RespondWithError(c, "1156", err.Error(), log)
			return
		}

		log.Info("PayPreOrder Response before encryption", zap.Any("prePayResponse", prePayResponse))
		encryption.EncryptResponseBody(c, prePayResponse, log)
	} else {
		// Handle error response
		log.Error("Swallow service responded with an error", zap.String("errorCode", paymentResponse.Body.ErrorCode), zap.String("errorMessage", paymentResponse.Body.ErrorMessage))
		utils.RespondWithError(c, "1160", paymentResponse.Body.ErrorMessage, log)
	}
}

func ProcessSwallowPaymentResponse(swallowPayResp payment.SwallowPrePaymentResponse, logger *zap.Logger) map[string]interface{} {

	// Process success case
	processedData := map[string]interface{}{
		"id":                            swallowPayResp.Body.Items.ID,
		"orderId":                       swallowPayResp.Body.Order.OrderID,
		"partnerOrderId":                swallowPayResp.Body.Order.PartnerOrderID,
		"partnerOrderGroupId":           swallowPayResp.Body.Order.PartnerOrderGroupID,
		"totalSelectedVariantsQuantity": swallowPayResp.Body.Order.TotalSelectedVariantsQuantity,
		"orderStatusCode":               swallowPayResp.Body.Order.OrderStatusCode,
		"customer":                      swallowPayResp.Body.Order.Customer,
		"actualCustomer":                swallowPayResp.Body.Order.ActualCustomer,
	}

	// Extract ItemIDs from `Body.Items.Items`
	var itemIds []string
	for _, item := range swallowPayResp.Body.Items.Items {
		itemIds = append(itemIds, item.ItemID)
	}
	processedData["itemIds"] = itemIds

	// Extract vouchers from `OrderVariants`
	var extractedVouchers []map[string]interface{}
	for _, orderVariant := range swallowPayResp.Body.Order.OrderVariants {
		for _, item := range orderVariant.OrderVariantItems {
			voucherCode := item.Voucher.VoucherCode
			voucherType := getVoucherType(item.Voucher.VoucherDisplayTypeCode)

			if voucherCode == "" {
				logger.Warn("Voucher code is missing",
					zap.Int("orderVariantItemId", item.OrderVariantItemID),
					zap.String("variantName", orderVariant.VariantName))
			}

			extractedVouchers = append(extractedVouchers, map[string]interface{}{
				"voucherCode": voucherCode,
				"voucherType": voucherType,
			})
		}
	}
	processedData["vouchers"] = extractedVouchers

	return processedData
}

// Function to map display type to voucher type
func getVoucherType(displayType string) int {
	switch displayType {
	case "BARCODE":
		return 7
	case "QR":
		return 3
	default:
		return 6 // PDF
	}
}

func MapToPrePaymentResponse(processedData map[string]interface{}, logger *zap.Logger, isSuccess bool, resultMessage string) (*prePaymentResponse.PrePaymentResponse, error) {
	header := prePaymentResponse.ResponseHeader{
		ResultCode:    "0000",
		ResultMessage: resultMessage,
	}

	// Handle failure case
	if errorCode, hasErrorCode := processedData["errorCode"]; hasErrorCode {
		logger.Info("Error in processed data",
			zap.String("ErrorCode", fmt.Sprintf("%v", errorCode)),
			zap.Any("ErrorMessage", processedData["errorMessage"]))

		if errorMessage, ok := processedData["errorMessage"].(string); ok && strings.Contains(errorMessage, "no order waiting list") {
			header.ResultCode = "0000"
			header.ResultMessage = "Operation Successful"
		} else {
			header.ResultCode = "1105"
			header.ResultMessage = fmt.Sprintf("Error: %v", processedData["errorMessage"])
		}
		return &prePaymentResponse.PrePaymentResponse{Header: header}, nil
	}

	// Determine SupplierConfirmType
	vouchers, hasVouchers := processedData["vouchers"].([]map[string]interface{})
	var supplierConfirmType int // Default to 1 unless a voucherCode is empty

	if hasVouchers {
		for _, voucher := range vouchers {
			voucherCode := stringFromInterface(voucher["voucherCode"]) // Ensure we get a valid string

			// If any voucherCode is empty, set supplierConfirmType to 2
			if voucherCode == "" {
				supplierConfirmType = 2
				break
			}
		}
	} else {
		supplierConfirmType = 1 // No vouchers indicate SupplierConfirmType is 2
	}

	payResp := &prePaymentResponse.PrePaymentResponse{
		Header: header,
		Body: prePaymentResponse.ResponseBody{
			OtaOrderID:          fmt.Sprintf("%v", processedData["partnerOrderId"]),
			SupplierOrderID:     fmt.Sprintf("%v", processedData["orderId"]),
			SupplierConfirmType: supplierConfirmType,
			VoucherSender:       1,
			Vouchers:            []prePaymentResponse.Voucher{},
			OrderExtendMessage:  "",
			Items:               []prePaymentResponse.ResponseItem{},
		},
	}

	// Populate items
	itemIds, hasItems := processedData["itemIds"].([]string) // Ensure it's treated as []string
	if hasItems {
		for _, itemId := range itemIds {
			item := prePaymentResponse.ResponseItem{
				ItemID:               itemId,
				IsCredentialVouchers: 0, // Default to 0 unless overridden
				PassengerVouchers:    []prePaymentResponse.PassengerVoucher{},
				Inventorys:           []prePaymentResponse.Inventory{},
			}

			payResp.Body.Items = append(payResp.Body.Items, item)
		}
	} else {
		logger.Warn("No valid itemIds found in processed data")
	}

	// Populate vouchers only if SupplierConfirmType is 1
	if isSuccess && supplierConfirmType == 1 {
		if hasVouchers {
			for _, voucher := range vouchers {
				voucherType := intFromInterface(voucher["voucherType"])

				responseVoucher := prePaymentResponse.Voucher{
					ItemID:          stringFromInterface(voucher["itemId"]),    // Ensure empty string if nil
					VoucherID:       stringFromInterface(voucher["voucherId"]), // Ensure empty string if nil
					VoucherType:     voucherType,
					VoucherCode:     "",
					VoucherData:     stringFromInterface(voucher["voucherData"]),     // Ensure empty string if nil
					VoucherSeatInfo: stringFromInterface(voucher["voucherSeatInfo"]), // Ensure empty string if nil
				}

				payResp.Body.Vouchers = append(payResp.Body.Vouchers, responseVoucher)
			}
		} else {
			logger.Warn("No valid vouchers found in processed data")
		}
	} else if supplierConfirmType == 2 {
		logger.Info("SupplierConfirmType is 2, vouchers will remain empty")
	}

	logger.Info("Successfully mapped processed data to PrePaymentResponse", zap.Any("response", payResp))
	return payResp, nil
}

// intFromInterface safely converts interface{} to int.
func intFromInterface(value interface{}) int {
	switch v := value.(type) {
	case int:
		return v
	case float64:
		return int(v)
	case string:
		i, err := strconv.Atoi(v)
		if err != nil {
			return 0
		}
		return i
	default:
		return 0
	}
}

// stringFromInterface ensures nil values are converted to empty strings.
func stringFromInterface(value interface{}) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	default:
		return fmt.Sprintf("%v", v)
	}
}
