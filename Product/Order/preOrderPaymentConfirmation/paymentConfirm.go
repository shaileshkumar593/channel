package preOrderPaymentConfirmation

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

func PreOrderPaymentConfirmation(c *gin.Context) {
	logger, _ := c.MustGet("logger").(*zap.Logger)
	serviceName := "PayPreOrderConfirm"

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

	// Map the NotifyRequest to PrePaymentConfirmationRequest
	preOrderConfirmRespBody := PreOrderConfirmationMapper(notifyRequest, logger)
	partnerChannelURL := createResponse.ChooseChannelOrderNotifyURL(notifyRequest, logger)
	creds, err := config.GetChannelCreds(notifyRequest.TripResp.Order.PartnerOrderChannelCode)
	if err != nil {
		utils.RespondWithError(c, "1154", err.Error(), logger)
	}
	// Encrypt the response body
	if partnerChannelURL != "" && creds != nil {
		encBody, err := encryption.EncryptOutgoingBody(c, preOrderConfirmRespBody, creds)
		if err != nil {
			logger.Error("Error encrypting body", zap.Error(err))
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Create the final response
		finalResponse := createResponse.MakeNotifyResponse(c, serviceName, encBody)

		// Send the final response
		createResponse.SendFinalResponse(c, partnerChannelURL, finalResponse, logger)

	}

}

func PreOrderConfirmationMapper(notifyRequest request.NotifyRequest, logger *zap.Logger) PrePaymentConfirmationRequest {
	logger.Info("Mapping NotifyRequest to PrePaymentConfirmationRequest")

	// Base response with default failure
	resp := PrePaymentConfirmationRequest{
		SequenceId:           notifyRequest.SequenceIdGen,
		OtaOrderId:           notifyRequest.TripResp.Order.PartnerOrderId,
		SupplierOrderId:      fmt.Sprintf("%d", notifyRequest.TripResp.Order.OrderId),
		ConfirmResultCode:    "1101",
		ConfirmResultMessage: "Operation failed",
		VoucherSender:        1,
		Vouchers:             make([]PrePaymentConfirmationVoucher, 0),
		OrderExtendMessage:   "",
		Items:                make([]PrePaymentConfirmationItem, 0),
	}

	// Success case
	if notifyRequest.TripResp.Order.OrderStatusCode == "DONE" &&
		len(notifyRequest.TripResp.Order.OrderVariants) > 0 {
		resp.ConfirmResultCode = "0000"
		resp.ConfirmResultMessage = "Operation successful"
	}

	// Quick lookup of PLU→ItemID
	pluToItemID := make(map[string]string, len(notifyRequest.TripResp.Items.Items))
	for _, item := range notifyRequest.TripResp.Items.Items {
		pluToItemID[item.PLU] = item.ItemID
	}

	// Map vouchers
	pluVariants := make([]string, 0, len(notifyRequest.TripResp.Order.OrderVariants)) // length 0, capacity 20

	// Map vouchers
	for _, variant := range notifyRequest.TripResp.Order.OrderVariants {
		var plu string
		switch {
		case variant.Date != "" && variant.Time != "":
			// both date and time present
			plu = fmt.Sprintf("%d|%d|%d|%s|%s",
				variant.ProductId,
				variant.ProductVersion,
				variant.VariantId,
				variant.Date,
				variant.Time,
			)
		case variant.Date != "":
			// date present, time empty
			plu = fmt.Sprintf("%d|%d|%d|%s|",
				variant.ProductId,
				variant.ProductVersion,
				variant.VariantId,
				variant.Date,
			)
		default:
			// date and time empty
			plu = fmt.Sprintf("%d|%d|%d||",
				variant.ProductId,
				variant.ProductVersion,
				variant.VariantId,
			)
		}
		pluVariants = append(pluVariants, plu)

		// Lookup the corresponding item ID, defaulting to "0" if not found
		itemID, ok := pluToItemID[plu]
		if !ok {
			itemID = "0"
		}

		for _, vi := range variant.OrderVariantItems {
			v := PrePaymentConfirmationVoucher{
				ItemId:          itemID,
				VoucherId:       "",
				VoucherType:     mapVoucherType(vi.Voucher.VoucherDisplayTypeCode),
				VoucherCode:     "", // not required,
				VoucherData:     deriveVoucherData(vi.Voucher),
				VoucherSeatInfo: "",
			}
			resp.Vouchers = append(resp.Vouchers, v)
		}
	}

	// Map items (credential flags, passenger vouchers, inventorys)
	for _, in := range notifyRequest.TripResp.Items.Items {
		item := PrePaymentConfirmationItem{
			ItemId:               in.ItemID,
			IsCredentialVouchers: 0, // assuming this field exists
			PassengerVouchers:    make([]PrePaymentConfirmationPassengerVoucher, 0),
			Inventorys:           make([]PrePaymentConfirmationInventory, 0),
		}

		resp.Items = append(resp.Items, item)
	}

	logger.Info("Mapped PrePaymentConfirmationRequest", zap.Any("body", resp))
	return resp
}

func deriveVoucherData(v request.Voucher) string {
	switch v.VoucherProvideStatusCode {
	case "PROVIDED", "CHECKING":
		return v.VoucherCode
	case "NON_PROVIDED":
		return v.PdfUrl
	default:
		return ""
	}
}

func mapVoucherType(displayType string) int {
	switch displayType {
	case "BARCODE":
		return 7
	case "QR":
		return 3
	default:
		return 6
	}
}
