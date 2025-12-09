package OrderCancellation

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"io"
	"net/http"
	"swallow-channel/Product/transport/request"
	"swallow-channel/Product/transport/response"
	"swallow-channel/interservice/sender/cancellation"
	"swallow-channel/utils"
)

func OrderCancellation(c *gin.Context) {
	// Retrieve the logger from context (passed by middleware)
	logger, _ := c.MustGet("logger").(*zap.Logger)
	logger.Info("Request received in Cancel Order API")
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	// Bind the req JSON into the PreOrderRequest struct

	var req CancellationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Invalid req body", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "2110",
				ResultMessage: err.Error(),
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
	cancellation.SendCancellationRequest(c, reqData)
}
