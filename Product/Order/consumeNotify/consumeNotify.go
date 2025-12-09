package consumeNotify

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
	"time"
)

func OrderConsume(c *gin.Context) {
	logger, _ := c.MustGet("logger").(*zap.Logger)
	serviceName := "OrderConsumedNotice"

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

	// Map the NotifyRequest to the ConsumeNotifyBody
	consumeNotifyBody := ConsumptionMapper(notifyRequest, logger)
	channelURL := createResponse.ChooseChannelOrderNotifyURL(notifyRequest, logger)

	creds, err := config.GetChannelCreds(notifyRequest.TripResp.Order.PartnerOrderChannelCode)
	if err != nil {
		utils.RespondWithError(c, "1154", err.Error(), logger)
	}

	if channelURL != "" && creds != nil {
		// Encrypt the response body
		encBody, err := encryption.EncryptOutgoingBody(c, consumeNotifyBody, creds)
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

func ConsumptionMapper(notifyRequest request.NotifyRequest, logger *zap.Logger) OrderConsumeNotify {
	logger.Info("Mapping NotifyRequest to ConsumeNotifyBody")

	// 1) Initialize the response object
	consumeNotifyBody := OrderConsumeNotify{
		SequenceID: notifyRequest.SequenceIdGen,
		OTAOrderID: notifyRequest.TripResp.Order.PartnerOrderId,
		SupplierOrderID: fmt.Sprintf(
			"%d", notifyRequest.TripResp.Order.OrderId,
		),
		Items:    []OrderItemDetail{},
		Remark:   "",
		Discount: nil,
	}

	// 2) Build PLU → ItemID map
	pluToItemID := make(map[string]string, len(notifyRequest.TripResp.Items.Items))
	for _, itm := range notifyRequest.TripResp.Items.Items {
		pluToItemID[itm.PLU] = itm.ItemID
	}

	// 3) Accumulators
	var (
		vouchers    []ConsumedVoucher
		useQuantity int
		itemID      string
		startDate   string
		endDate     string
	)

	// 4) Loop through variants to fill accumulators
	for idx, ov := range notifyRequest.TripResp.Order.OrderVariants {
		// Parse dates on the first iteration
		if idx == 0 {
			if t, err := time.Parse(time.RFC3339, ov.ValidityPeriod.StartDateTime); err == nil {
				startDate = t.Format("2006-01-02")
			}
			if t, err := time.Parse(time.RFC3339, ov.ValidityPeriod.EndDateTime); err == nil {
				endDate = t.Format("2006-01-02")
			}
		}

		// Collect used vouchers
		if ov.OrderVariantStatusTypeCode == "USED" {
			for _, vi := range ov.OrderVariantItems {
				useQuantity++
				if vi.Voucher.VoucherCode != "" {
					vouchers = append(vouchers, ConsumedVoucher{
						VoucherID: vi.Voucher.VoucherCode,
					})
				}
				if vi.Voucher.PdfUrl != "" {
					vouchers = append(vouchers, ConsumedVoucher{
						VoucherID: vi.Voucher.PdfUrl,
					})
				}

			}
		}

		// Determine itemID once (first matching PLU)
		if itemID == "" {
			pluFull := fmt.Sprintf(
				"%d|%d|%d|%s|%s",
				ov.ProductId, ov.ProductVersion,
				ov.VariantId, ov.Date, ov.Time,
			)
			pluDateOnly := fmt.Sprintf(
				"%d|%d|%d|%s",
				ov.ProductId, ov.ProductVersion,
				ov.VariantId, ov.Date,
			)
			pluBasic := fmt.Sprintf(
				"%d|%d|%d",
				ov.ProductId, ov.ProductVersion,
				ov.VariantId,
			)

			var ok bool
			if itemID, ok = pluToItemID[pluFull]; !ok {
				if itemID, ok = pluToItemID[pluDateOnly]; !ok {
					if itemID, ok = pluToItemID[pluBasic]; !ok {
						itemID = "0"
					}
				}
			}
		}
	}

	// 5) Build and append the single aggregated OrderItemDetail
	consumeNotifyBody.Items = append(consumeNotifyBody.Items, OrderItemDetail{
		ItemID:       itemID,
		UseStartDate: startDate,
		UseEndDate:   endDate,
		UseQuantity:  &useQuantity,
		Vouchers:     vouchers,
	})

	logger.Info(
		"Mapped response body",
		zap.Any("consumeNotifyBody", consumeNotifyBody),
	)
	return consumeNotifyBody
}
