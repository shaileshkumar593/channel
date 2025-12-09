package Balance

import (
	"database/sql"
	"errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"strconv"
	"swallow-channel/Product/Order/Balance/balanceResponse"
	"swallow-channel/Product/transport/response"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/repository/postgres/query"
	"swallow-channel/utils"
)

func GetBalanceByVendorID(c *gin.Context) {
	logger, exists := c.MustGet("logger").(*zap.Logger)
	if !exists {
		// Handle the case where the logger is missing from the context
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Logger not found in context"})
		return
	}
	db, exists := c.MustGet("db").(*sql.DB) // Get the DB from the context

	if !exists {
		// Handle the case where the logger is missing from the context
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "db not found in context"})
		return
	}

	logger.Info("Request received in SupplierBalance Inquiry API")

	var req SupplierBalance
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Invalid request body", zap.Error(err))
		invalidVendorResponse := response.InvalidVendorId{
			Header: response.ResultHeader{
				ResultCode:    "7105",
				ResultMessage: "Vendor ID is required",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, invalidVendorResponse)
		return
	}

	if req.VendorID != config.VendorID {
		logger.Error("Invalid vendorID", zap.Int("vendorID", int(req.VendorID)))
		invalidVendorResponse := response.InvalidVendorId{
			Header: response.ResultHeader{
				ResultCode:    "7001",
				ResultMessage: "The supplier account does not exist",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, invalidVendorResponse)
		return
	}

	vendorMap := map[int64]string{
		req.VendorID: "ctrip",
	}

	value := vendorMap[req.VendorID]
	dbResponse, err := query.BalanceQueryByVendorID(c.Request.Context(), db, value)

	if err != nil {
		logger.Error("Failed to fetch balance", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch balance", "details": err.Error()})
		return
	}

	// Map database supplierBalanceResponse to AccountBalanceInfo
	accountBalanceInfo, err := MapDbResponse(dbResponse, req.VendorID)
	if err != nil {
		logger.Error("Failed to map balance supplierBalanceResponse", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to map balance supplierBalanceResponse", "details": err.Error()})
		return
	}

	creds, err := config.GetChannelCreds(config.AccountID)
	if err != nil {
		utils.RespondWithError(c, "1154", err.Error(), logger)
	}

	encBody, err := encryption.EncryptOutgoingBody(c, accountBalanceInfo, creds)
	if err != nil {
		logger.Error("Error encrypting body", zap.Error(err))
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	// All errors are handled above this point
	finalResponse := balanceResponse.SupplierBalanceResponse{
		Header: balanceResponse.Header{
			ResultCode:    "0000",
			ResultMessage: "Operation Successful",
		},
		Body: encBody,
	}

	c.JSON(http.StatusOK, finalResponse)
}

// MapDbResponse maps the DB response to the AccountBalanceInfo struct
func MapDbResponse(dbResponse *balanceResponse.DbBalanceResponse, vendorId int64) (*balanceResponse.AccountBalanceInfo, error) {
	if dbResponse == nil {
		return nil, errors.New("empty database response")
	}
	// Parse the Balance from string to float64
	balance, err := strconv.ParseFloat(dbResponse.Balance, 64)
	if err != nil {
		return nil, err
	}

	return &balanceResponse.AccountBalanceInfo{
		VendorID:                     vendorId, // Add VendorID from config
		CreditAccountBalance:         &balance,
		CreditAccountBalanceCurrency: dbResponse.CurrencyName,
	}, nil
}
