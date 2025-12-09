package OrderCancellationConfirmation

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"swallow-channel/Product/Order/common/createResponse"
	"swallow-channel/Product/transport/request"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/utils"
)

func ConfirmOrderCancellation(c *gin.Context) {
	logger, _ := c.MustGet("logger").(*zap.Logger)
	serviceName := "CancelOrderConfirm"

	// Retrieve the unmarshalled NotifyRequest struct from the context
	notifyReq, exists := c.Get("notifyReq")
	if !exists {
		logger.Error("NotifyRequest not found in context")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "NotifyRequest not found in context"})
		return
	}

	// Type assertion to NotifyRequest
	notifyRequest, ok := notifyReq.(request.NotifyRequest)
	if !ok {
		logger.Error("Failed to assert NotifyRequest type")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	// Map the NotifyRequest to the CancellationConfirmationRequest
	cancelConfirmBody := CancelAckMapper(notifyRequest, logger)
	channelURL := createResponse.ChooseChannelOrderNotifyURL(notifyRequest, logger)

	creds, err := config.GetChannelCreds(notifyRequest.TripResp.Order.PartnerOrderChannelCode)
	if err != nil {
		utils.RespondWithError(c, "1154", err.Error(), logger)
	}

	if channelURL != "" && creds != nil {
		// Encrypt the response body
		encBody, err := encryption.EncryptOutgoingBody(c, cancelConfirmBody, creds)
		if err != nil {
			logger.Error("Error encrypting body", zap.Error(err))
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Create the final response
		finalResponse := createResponse.MakeNotifyResponse(c, serviceName, encBody)

		// Send the final response
		createResponse.SendFinalResponse(c, channelURL, finalResponse, logger)
	}

}

func CancelAckMapper(notifyRequest request.NotifyRequest, logger *zap.Logger) CancellationConfirmationRequest {
	logger.Info("Mapping NotifyRequest to CancellationConfirmationRequest")

	// Initialize the response
	cancelConfirmBody := CancellationConfirmationRequest{
		SequenceID:           notifyRequest.SequenceIdGen,
		OtaOrderID:           notifyRequest.TripResp.Order.PartnerOrderId,
		SupplierOrderID:      fmt.Sprintf("%d", notifyRequest.TripResp.Order.OrderId),
		ConfirmResultCode:    "0000",
		ConfirmResultMessage: "Operation Successful",
		Items:                make([]CancellationConfirmationItem, 0, len(notifyRequest.TripResp.Order.OrderVariants)),
	}

	// 1) PLU → ItemID lookup
	pluToItemID := make(map[string]string, len(notifyRequest.TripResp.Items.Items))
	for _, item := range notifyRequest.TripResp.Items.Items {
		pluToItemID[item.PLU] = item.ItemID
	}

	// 2) Temp structures for ordered accumulation
	itemVoucherMap := make(map[string][]CancellationVoucher)
	itemOrder := make([]string, 0, len(notifyRequest.TripResp.Order.OrderVariants))

	for _, variant := range notifyRequest.TripResp.Order.OrderVariants {
		// A) Update overall failure status if needed
		if variant.CancelStatusCode == "FAIL" {
			cancelConfirmBody.ConfirmResultCode = "2101"
			if variant.CancelFailReasonCode != "" {
				cancelConfirmBody.ConfirmResultMessage = variant.CancelFailReasonCode
			} else {
				cancelConfirmBody.ConfirmResultMessage = "Cancellation failed for unknown reason"
			}
		}

		// B) Build PLU key
		var plu string
		switch {
		case variant.Date != "" && variant.Time != "":
			plu = fmt.Sprintf("%d|%d|%d|%s|%s",
				variant.ProductId, variant.ProductVersion, variant.VariantId,
				variant.Date, variant.Time,
			)
		case variant.Date != "":
			plu = fmt.Sprintf("%d|%d|%d|%s|",
				variant.ProductId, variant.ProductVersion, variant.VariantId,
				variant.Date,
			)
		default:
			plu = fmt.Sprintf("%d|%d|%d||",
				variant.ProductId, variant.ProductVersion, variant.VariantId,
			)
		}

		// C) Lookup ItemID (default to "0")
		itemID, ok := pluToItemID[plu]
		if !ok {
			itemID = "0"
		}

		// D) Ensure we include this item in order, exactly once
		if _, seen := itemVoucherMap[itemID]; !seen {
			itemVoucherMap[itemID] = nil
			itemOrder = append(itemOrder, itemID)
		}

		// E) If it's a supplier rejection, set code/message and skip vouchers
		if variant.CancelRejectTypeCode != "" {
			cancelConfirmBody.ConfirmResultCode = "2102"
			cancelConfirmBody.ConfirmResultMessage = variant.Message
			continue
		}

		// F) Otherwise, collect only CANCELED/CANCELING vouchers
		for _, vi := range variant.OrderVariantItems {
			if status := vi.Voucher.VoucherProvideStatusCode; status == "CANCELED" || status == "CANCELING" {
				if vi.Voucher.VoucherCode != "" {
					itemVoucherMap[itemID] = append(itemVoucherMap[itemID], CancellationVoucher{
						VoucherID: vi.Voucher.VoucherCode,
					})
				}
				if vi.Voucher.PdfUrl != "" {
					itemVoucherMap[itemID] = append(itemVoucherMap[itemID], CancellationVoucher{
						VoucherID: vi.Voucher.PdfUrl,
					})
				}
			}
		}
		// If no vouchers were appended, we'll end up with an empty slice—but item is still in the list,
		// which is exactly what we want when there simply aren’t any to send.
	}

	// 3) Build final Items slice in original order
	for _, itemID := range itemOrder {
		cancelConfirmBody.Items = append(cancelConfirmBody.Items, CancellationConfirmationItem{
			ItemID:   itemID,
			Vouchers: itemVoucherMap[itemID],
		})
	}

	logger.Info("Mapped CancellationConfirmationRequest", zap.Any("body", cancelConfirmBody))
	return cancelConfirmBody
}
