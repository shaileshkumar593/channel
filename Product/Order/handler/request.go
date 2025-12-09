package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"swallow-channel/Product/Availabilty/inventory"
	"swallow-channel/Product/Availabilty/price"
	"swallow-channel/Product/Content/common/constant"
	"swallow-channel/Product/Content/common/parser"
	"swallow-channel/Product/Content/image"
	"swallow-channel/Product/Content/syncPackage"
	"swallow-channel/Product/Content/syncProduct"
	"swallow-channel/Product/Order/Balance"
	"swallow-channel/Product/Order/OrderCancellation"
	"swallow-channel/Product/Order/OrderCancellationConfirmation"
	"swallow-channel/Product/Order/PreOrderCancellation"
	"swallow-channel/Product/Order/PreOrderPayment"
	"swallow-channel/Product/Order/consumeNotify"
	"swallow-channel/Product/Order/inquiry"
	"swallow-channel/Product/Order/preOrderCreation"
	"swallow-channel/Product/Order/preOrderPaymentConfirmation"
	"swallow-channel/Product/ProductList"
	"swallow-channel/Product/transport/request"
	"swallow-channel/Product/transport/response"
	"swallow-channel/middleware/decryption"
	"swallow-channel/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// SUPPORT IDEMPOTENT : GGT receives the pre-order request from trip, it must check if the same batch of trip's order numbers
// exists in the DB and payment is successful then, return the same order numbers else process the pre-order request

// return the result within 8 seconds
// Test URL - http://swallow-supplier-dev.hprotravel.tech/

// When Trip requests supplier’s interface, if it is abnormal or overtime,
// Todo: Trip will do the compensation process 3 times with the batch code,
// please return the same result with the same batch code.

// Todo: when supplier requests Trip interface，If the supplier does not receive the Trip result due to network overtime or other reasons
// please use the same message to retry Trip interface.

func UniversalOrderRequestHandler(c *gin.Context) {
	// Step 1: Try to get the logger from the context
	logger, exists := c.MustGet("logger").(*zap.Logger)
	if !exists {
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1104",
				ResultMessage: "Internal Server Error",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return
	}

	// Step 2: Unmarshal the incoming JSON request
	var encReq request.IncomingRequest
	if err := c.ShouldBindJSON(&encReq); err != nil {
		logger.Error("Unable to unmarshal to IncomingRequest", zap.Error(err))
		utils.RespondWithError(c, "1110", err.Error(), logger)
		return
	}
	c.Set("encReq", encReq)

	// Step 3: Signature verification and decryption of the request
	validationMiddleware := decryption.RequestValidationMiddleware(logger)
	validationMiddleware(c)

	// Check if the middleware aborted the context
	if c.IsAborted() {
		// If the request was aborted, stop further processing
		return
	}

	// Step 4: Forward to the appropriate handler based on serviceName
	serviceName := encReq.Header.ServiceName
	logger.Info("Forwarding decrypted request based on serviceName", zap.String("serviceName", serviceName))

	switch serviceName {
	case "CreatePreOrder":
		preOrderCreation.CreatePreOrder(c)

	case "PayPreOrder":
		PreOrderPayment.PreOrderPayment(c)

	case "CancelPreOrder":
		PreOrderCancellation.PreOrderCancellation(c)

	case "CancelOrder":
		OrderCancellation.OrderCancellation(c)

	case "QueryOrder":
		inquiry.GetOrderDetails(c)

	case "SupplierBalanceQuery":
		Balance.GetBalanceByVendorID(c)

	case "QueryProduct":
		ProductList.GetProductDetails(c)

	default:
		logger.Error("Unknown serviceName", zap.String("serviceName", serviceName))
		utils.RespondWithError(c, "1197", "Unknown or empty ServiceName", logger)
		return
	}

	// Step 5: Log response status
	logger.Info("Processed decryptedRequest", zap.Int("status", c.Writer.Status()))
}

func UniversalNotifyRequestHandler(c *gin.Context) {
	// Step 1: Try to get the logger from the context
	logger, exists := c.MustGet("logger").(*zap.Logger)
	if !exists {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Logger not found in context"})
		return
	}

	// Step 2: Define the NotifyRequest struct from the request package
	var notifyReq request.NotifyRequest

	// Step 3: Read the request body and unmarshal into the struct
	bodyBytes, err := io.ReadAll(c.Request.Body)
	logger.Info("Request body", zap.String("body", string(bodyBytes)))
	if err != nil {
		logger.Error("Failed to read request body", zap.Error(err))
		utils.RespondWithError(c, "1198", err.Error(), logger)
		return
	}

	if err := json.Unmarshal(bodyBytes, &notifyReq); err != nil {
		logger.Error("Failed to parse request JSON", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1198",
				ResultMessage: err.Error(),
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return
	}

	// Step 4: Log the fully populated struct, including sequenceIdGen
	logger.Info("Successfully unmarshalled NotifyRequest",
		zap.Any("full_request", notifyReq),
		zap.String("sequenceIdGen", notifyReq.SequenceIdGen),
	)

	// Step 4: Log the unmarshalled data
	logger.Info("Successfully unmarshalled request", zap.Any("request", notifyReq))

	// Step 5: Set the unmarshalled request in the Gin context for downstream usage
	c.Set("notifyReq", notifyReq)

	// Step 6: Extract the service name from the `Message` field
	serviceName := notifyReq.Message

	logger.Info("Forwarding notify request based on serviceName", zap.String("serviceName", serviceName))

	// Step 7: Route the request to the appropriate handler based on serviceName
	switch serviceName {
	case "VoucherUpdateNotify", "BulkVoucherUpdateNotify":
		preOrderPaymentConfirmation.PreOrderPaymentConfirmation(c)

	case "CancelAckNotify", "ForcedCancelNotify":
		OrderCancellationConfirmation.ConfirmOrderCancellation(c)

	case "ConsumeRestoreNotify":
		consumeNotify.OrderConsume(c)

	case "InventoryNotify":
		inventory.SyncInventory(c)

	case "PriceNotify":
		price.SyncPrice(c)

	default:
		logger.Error("Unknown or empty serviceName", zap.String("serviceName", serviceName))
		utils.RespondWithError(c, "1199", "Unknown or empty ServiceName", logger)
		return
	}

	// Step 8: Log response status
	logger.Info("Processed notifyRequest", zap.Int("status", c.Writer.Status()))
}

func UniversalAvailabilitySyncHandler(c *gin.Context) {
	logger, exists := c.MustGet("logger").(*zap.Logger)
	if !exists {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Logger not found in context"})
		return
	}

	// Step 3: Use a JSON decoder for efficient streaming
	var syncReq request.SyncPriceInventories
	decoder := json.NewDecoder(c.Request.Body)

	if err := decoder.Decode(&syncReq); err != nil {
		logger.Error("Failed to parse request JSON", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1198",
				ResultMessage: err.Error(),
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		utils.RespondWithError(c, "1198", err.Error(), logger)
		return
	}
	if syncReq.Message == "Inventory" {
		c.Set("syncReq", syncReq)
		parser.AvailabilitySyncHandler(c)
		inventory.SyncInventory(c)
		price.SyncPrice(c)
	}
	c.JSON(http.StatusOK, gin.H{"message": "Request processed successfully"})
}

// UniversalContentSyncHandler processes content sync requests dynamically
func UniversalContentSyncHandler(c *gin.Context) {
	logger, exists := c.MustGet("logger").(*zap.Logger)
	if !exists {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Logger not found in context"})
		return
	}
	logger.Info("Request received in UniversalContentSyncHandler")

	// Parse request JSON
	var uploadReq request.ContentSyncRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&uploadReq); err != nil {
		logAndRespondError(c, logger, "Failed to parse request JSON", err, "1198")
		return
	}
	c.Set("uploadReq", uploadReq)

	// Directly unmarshal based on message type
	switch uploadReq.Message {
	case constant.ImageSyncMessage:
		var payload []request.ImagePayload
		if err := json.Unmarshal(uploadReq.Data, &payload); err != nil {
			logAndRespondError(c, logger, "Failed to parse ImageSync payload", err, "1198")
			return
		}
		// Store parsed payload in context
		c.Set("imagePayload", payload)
		image.SyncImageToTrip(c)

	case constant.ProductSyncMessage:
		var payload []request.ProductPayload
		if err := json.Unmarshal(uploadReq.Data, &payload); err != nil {
			logAndRespondError(c, logger, "Failed to parse ProductSync payload", err, "1198")
			return
		}
		// Store parsed payload in context
		c.Set("productPayload", payload)
		syncProduct.SyncProductsToTrip(c)

	case constant.PackageSyncMessage:
		var payload []request.PackagePayload
		if err := json.Unmarshal(uploadReq.Data, &payload); err != nil {
			logAndRespondError(c, logger, "Failed to parse PackageSync payload", err, "1198")
			return
		}
		// Store parsed payload in context
		c.Set("packagePayload", payload)
		syncPackage.PackageSyncToTrip(c)

	default:
		logAndRespondError(c, logger, "Unknown or empty ServiceName", nil, "1199")
	}
}

// logAndRespondError standardizes error logging and response formatting
func logAndRespondError(c *gin.Context, logger *zap.Logger, message string, err error, code string) {
	fields := []zap.Field{zap.String("resultCode", code)}
	if err != nil {
		fields = append(fields, zap.Error(err))
	}

	logger.Error(message, fields...)
	failedResponse := response.TripErrorResponse{
		Header: response.ResultHeader{
			ResultCode:    code,
			ResultMessage: message,
		},
	}
	c.AbortWithStatusJSON(http.StatusInternalServerError, failedResponse)
}
