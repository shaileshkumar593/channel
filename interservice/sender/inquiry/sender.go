package inquiry

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"strings"
	"swallow-channel/Product/Order/common/swallowResponse/inquiry"
	"swallow-channel/Product/Order/inquiry/inquiryResponse"
	"swallow-channel/Product/transport/response"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/utils"
	"time"
)

// SendOrderInquiryToSwallow forwards an order inquiry request to Swallow service with retries and optimized error handling.
func SendOrderInquiryToSwallow(c *gin.Context, data any) {
	logger, exists := c.Get("logger")
	if !exists {
		logger = zap.NewNop()
	}
	log := logger.(*zap.Logger)

	log.Info("Request received in SendOrderInquiryToSwallow")

	// Marshal request data
	requestBody, err := json.Marshal(data)
	if err != nil {
		log.Error("Failed to marshal request data", zap.Error(err))
		utils.RespondWithError(c, "4105", "Invalid request payload", log)
		return
	}

	// Set request context
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	swallowURL := config.SwallowUrl + "/v1/ggt/order"

	// Perform request with retry logic
	respBody, _ := utils.SendWithRetry(ctx, swallowURL, requestBody, log)

	log.Info("response received from swallow in Query order", zap.String("body", string(respBody)))

	// Parse response
	var orderInquiryResponse inquiry.OrderInquiryResponse
	if err := json.Unmarshal(respBody, &orderInquiryResponse); err != nil {
		log.Error("Failed to parse Swallow service response", zap.Error(err))
		utils.RespondWithError(c, "4110", err.Error(), log)
		return
	}

	if strings.Contains(orderInquiryResponse.Body.ErrorMessage, "no document exist") {
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "4001",
				ResultMessage: orderInquiryResponse.Body.ErrorMessage,
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return
	}

	log.Info("Inquiry Response", zap.Any("order_inquiry", orderInquiryResponse))

	// Map the processed data to OrderInquiryResponse
	toInquiryResponse, err := MapToInquiryResponse(orderInquiryResponse, c)
	if err != nil {
		log.Error("Failed to map response", zap.Error(err))
		utils.RespondWithError(c, "4110", err.Error(), log)
		return
	}

	log.Info("QueryOrder Response before encryption", zap.Any("QueryOrderResponse", toInquiryResponse))
	encryption.EncryptResponseBody(c, toInquiryResponse, log)
}

func MapToInquiryResponse(swallowInquiryResp inquiry.OrderInquiryResponse, c *gin.Context) (*inquiryResponse.OrderInquiryResponse, error) {
	logger, _ := c.MustGet("logger").(*zap.Logger)
	logger.Info("Request received in Order Inquiry mapper")

	header := inquiryResponse.Header{
		ResultCode:    "0000",
		ResultMessage: "Successful Operation",
	}

	// Initialize response body
	orderInquiryResponse := &inquiryResponse.OrderInquiryResponse{
		Header: header,
		Body: inquiryResponse.Body{
			OTAOrderID:      swallowInquiryResp.Body.Order.PartnerOrderID,
			SupplierOrderID: fmt.Sprintf("%d", swallowInquiryResp.Body.Order.OrderID),
			Items:           []inquiryResponse.OrderLineItem{},
		},
	}

	orderItems := swallowInquiryResp.Body.Items.Items // Extract OrderItems slice

	// Build a map for different PLU formats → ItemID
	pluToItemID := make(map[string]string)
	for _, item := range orderItems {
		pluToItemID[item.PLU] = item.ItemID
	}

	// Iterate over OrderVariants and populate OrderLineItems
	for _, orderVariant := range swallowInquiryResp.Body.Order.OrderVariants {
		// Generate possible PLU formats from OrderVariant
		pluFull := fmt.Sprintf("%d|%d|%d|%s|%s", orderVariant.ProductID, orderVariant.ProductVersion, orderVariant.VariantID, orderVariant.Date, orderVariant.Time)
		pluDateOnly := fmt.Sprintf("%d|%d|%d|%s", orderVariant.ProductID, orderVariant.ProductVersion, orderVariant.VariantID, orderVariant.Date)
		pluBasic := fmt.Sprintf("%d|%d|%d", orderVariant.ProductID, orderVariant.ProductVersion, orderVariant.VariantID)

		// Find the correct ItemID based on available PLU formats
		itemID, exists := pluToItemID[pluFull]
		if !exists {
			itemID, exists = pluToItemID[pluDateOnly] // Try Date-Only format
		}
		if !exists {
			itemID, exists = pluToItemID[pluBasic] // Try Basic format
		}
		if !exists {
			itemID = "0" // Default if no match is found
		}

		startDateTime, _ := time.Parse(time.RFC3339, orderVariant.ValidityPeriod.StartDateTime)
		endDateTime, _ := time.Parse(time.RFC3339, orderVariant.ValidityPeriod.EndDateTime)

		// Determine order status
		orderStatus, callBackStatus := determineOrderStatus(
			swallowInquiryResp.Body.Order.OrderStatusCode,
			orderVariant.OrderVariantStatusType,
			orderVariant.ReconciliationByDate,
		)

		// Populate Vouchers from OrderVariantItems
		var vouchers []inquiryResponse.Voucher

		useQuantity := 0 // Reset useQuantity for each OrderVariant
		cancelQuantity := 0
		for _, variantItem := range orderVariant.OrderVariantItems {
			voucherStatus := mapVoucherStatus(variantItem.Voucher.VoucherProvideStatusCode)
			vouchers = append(vouchers, inquiryResponse.Voucher{
				VoucherID:     variantItem.Voucher.VoucherCode,
				VoucherStatus: voucherStatus,
			})

			// Count vouchers that have been used
			if voucherStatus == 1 || (voucherStatus == 3 && orderVariant.OrderVariantStatusType == "USED") {
				useQuantity++
			}
			if (orderVariant.CancelStatusCode == "DIRECT") && voucherStatus == 4 {
				cancelQuantity++
			}

			if callBackStatus == 2 {
				cancelQuantity++
			}

			if callBackStatus == 3 {
				useQuantity++
			}

			if callBackStatus == 4 {
				useQuantity--
			}

		}

		// Populate Passengers (assuming a mapping is required)
		var passengers []inquiryResponse.Passenger
		// Implement any passenger-specific logic if needed

		// Populate OrderLineItem (ItemID now correctly mapped)
		orderLineItem := inquiryResponse.OrderLineItem{
			ItemID:         itemID, // Assigning ItemID using flexible PLU matching
			UseStartDate:   startDateTime.Format("2006-01-02"),
			UseEndDate:     endDateTime.Format("2006-01-02"),
			OrderStatus:    orderStatus,
			Quantity:       len(orderVariant.OrderVariantItems),
			UseQuantity:    useQuantity, // Counting "USED" vouchers
			CancelQuantity: cancelQuantity,
			Passengers:     passengers,
			Vouchers:       vouchers,
		}

		// Append each OrderVariant as a separate OrderLineItem
		orderInquiryResponse.Body.Items = append(orderInquiryResponse.Body.Items, orderLineItem)
	}

	return orderInquiryResponse, nil
}

func mapVoucherStatus(code string) int {
	switch code {
	case "PENDING":
		return 0
	case "USED":
		return 1
	case "CANCELED":
		return 2
	case "NON_PROVIDED":
		return 3
	case "PROVIDED":
		return 4
	case "CHECKING":
		return 5
	default:
		return 0
	}
}

// ReconcileOrderStatusCode defines the enum for reconcile order status codes
type ReconcileOrderStatusCode int

const (
	ReconcileCreated  ReconcileOrderStatusCode = iota + 1 // 1
	ReconcileCanceled                                     // 2
	ReconcileUsed                                         // 3
	ReconcileRestored                                     // 4
	ReconcileUnknown  ReconcileOrderStatusCode = 0        // Default for unknown codes
)

// StringToReconcileStatusCode maps string values to the corresponding enum
func stringToReconcileStatusCode(code string) ReconcileOrderStatusCode {
	switch code {
	case "CREATED":
		return ReconcileCreated
	case "CANCELED":
		return ReconcileCanceled
	case "USED":
		return ReconcileUsed
	case "RESTORED":
		return ReconcileRestored
	default:
		return ReconcileUnknown
	}
}

// Helper function to determine the order status

func determineOrderStatus(orderStatusCode, orderVariantStatusTypeCode string, reconciliations []inquiry.Reconciliation) (int, ReconcileOrderStatusCode) {
	reconcileOrderStatusCode := ReconcileUnknown
	if len(reconciliations) > 0 {
		reconcileOrderStatusCode = stringToReconcileStatusCode(reconciliations[0].ReconcileOrderStatusCode)
	}

	switch {

	case orderStatusCode == "DONE" && orderVariantStatusTypeCode == "NOT_USED":
		return 2, reconcileOrderStatusCode
	case orderStatusCode == "DONE" && orderVariantStatusTypeCode == "CANCELING":
		return 3, reconcileOrderStatusCode
	case orderStatusCode == "DONE" && orderVariantStatusTypeCode == "CANCELED":
		return 5, reconcileOrderStatusCode
	case orderStatusCode == "DONE" && orderVariantStatusTypeCode == "USED":
		return 8, reconcileOrderStatusCode
	case orderStatusCode == "DONE" && orderVariantStatusTypeCode == "NOT_USED" && reconcileOrderStatusCode == ReconcileCreated:
		return 13, reconcileOrderStatusCode
	case orderStatusCode == "PREPARE" && orderVariantStatusTypeCode == "CANCELED" && reconcileOrderStatusCode == ReconcileUnknown:
		return 14, reconcileOrderStatusCode
	case orderStatusCode == "PREPARE" && orderVariantStatusTypeCode == "NOT_USED" && reconcileOrderStatusCode == ReconcileUnknown: // 1 --> 11
		return 11, reconcileOrderStatusCode
	default:
		return 0, reconcileOrderStatusCode
	}

}
