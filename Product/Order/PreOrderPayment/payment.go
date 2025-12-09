package PreOrderPayment

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"io"
	"net/http"
	"swallow-channel/Product/transport/request"
	"swallow-channel/Product/transport/response"
	"swallow-channel/interservice/sender/payment"
	"swallow-channel/utils"
)

func PreOrderPayment(c *gin.Context) {
	logger, _ := c.MustGet("logger").(*zap.Logger)
	logger.Info("Request received in Pay Pre-order API")

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var req PreOrderPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Invalid req body", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1198",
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
	logger.Info("unmarshal PreOrderPayment success")

	reqData := request.SwallowRequest{
		Header: request.SwallowHeader{
			ServiceName: bodyObj.Header.ServiceName,
			RequestTime: bodyObj.Header.RequestTime,
		},
		DecryptedBody: string(bodyBytes),
	}
	logger.Info("reqData in payment", zap.Any("reqData", reqData))
	payment.SendPaymentRequest(c, reqData)

}
