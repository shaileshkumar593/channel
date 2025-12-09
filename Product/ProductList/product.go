package ProductList

import (
	"bytes"
	"io"
	"net/http"

	"swallow-channel/Product/transport/response"
	"swallow-channel/interservice/sender/queryProduct"
	"swallow-channel/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func GetProductDetails(c *gin.Context) {
	logger, _ := c.MustGet("logger").(*zap.Logger)
	logger.Info("Request received in Get Products Details API")
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// Bind the req JSON into the Query Product struct
	var req QueryProduct
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Invalid request body", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1010",
				ResultMessage: err.Error(),
			},
		}
		c.AbortWithStatusJSON(http.StatusBadRequest, failedResponse)
		return
	}
	if req.Type == 1 && req.ProductId != "" {
		logger.Error("Invalid request body: Product id should be empty for get all products")
		utils.RespondWithError(c, "1010", "Product id should be empty for get products by category", logger)
	}

	if req.Type == 2 && req.ProductId == "" {
		logger.Error("Invalid request body: Product id should be not be empty for get products by id")
		utils.RespondWithError(c, "1010", "Product id should be not be empty for get products by id", logger)
	}

	c.Set("getProductReqType", req.Type)
	c.Set("getProductReqProductId", req.ProductId)

	logger.Info("reqData in GetProductDetails", zap.Any("reqData", req))
	queryProduct.SendProductRequestToSwallow(c)
}
