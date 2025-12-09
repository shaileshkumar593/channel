package inquiry

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"io"
	"net/http"
	"swallow-channel/Product/transport/request"
	"swallow-channel/Product/transport/response"
	"swallow-channel/interservice/sender/inquiry"
	"swallow-channel/utils"
)

func GetOrderDetails(c *gin.Context) {
	// Retrieve the logger from context (passed by middleware)
	logger, _ := c.MustGet("logger").(*zap.Logger)
	logger.Info("Request received in Order Inquiry API")
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "4105",
				ResultMessage: "Internal Server Error",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	// Bind the req JSON into the PreOrderRequest struct

	var req OrderInquiry
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Invalid req body", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "4110",
				ResultMessage: "Invalid request body",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return
	}

	bodyObj, err := utils.GetAndAssertBody[request.IncomingRequest](c, "encReq")
	if err != nil {
		// Error response is already sent by the utility function
		logger.Error("Error getting body", zap.Error(err))
	}

	reqData := request.SwallowRequest{
		Header: request.SwallowHeader{
			ServiceName: bodyObj.Header.ServiceName,
			RequestTime: bodyObj.Header.RequestTime,
		},
		DecryptedBody: string(bodyBytes),
	}

	inquiry.SendOrderInquiryToSwallow(c, reqData)

}
