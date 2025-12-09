package PreOrderCancellation

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"io"
	"net/http"
	"swallow-channel/Product/Order/PreOrderCancellation/preOrderCancelResponse"
	"swallow-channel/Product/transport/response"
)

// PreOrderCancellation is used for the case of cancelling unpaid orders
func PreOrderCancellation(c *gin.Context) {
	// Retrieve the logger from context (passed by middleware)
	logger, _ := c.MustGet("logger").(*zap.Logger)
	logger.Info("Request received in Cancel Pre-Order API")
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	// Bind the req JSON into the PreOrderRequest struct

	var req PreOrderTimeoutCancellation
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

	cancelResponse := preOrderCancelResponse.PreOrderCancel{
		Header: preOrderCancelResponse.ResponseHeader{},
	}
	// No need to send this request to Yanolja as
	// for the case of unpaid order, orderId is not created on Yanolja System and hence
	// sending this request cause the error.
	// Secondly, in the above case order remain in prepare state until 5 minutes timeout and then get destroyed in Yanolja System
	// and no order is actually created
	// therefore sending 200 to trip directly makes no inconsistency in booking process
	// within 20 minutes if trip don't receive the vouchers, trip will send the pre-order cancellation, in case of delay in receiving the
	// voucher, if the voucher is sent after 20 minutes limit auto cancellation will be triggered again by trip, (post booking cancellation)
	// which is sent to yanolja
	logger.Info("Pre Order cancellation for channel Order Id", zap.String("channel order id", req.OtaOrderId))
	cancelResponse.Header.ResultCode = "0000"
	cancelResponse.Header.ResultMessage = "Operation Successful"
	c.JSON(200, cancelResponse)

	/*bodyObj, err := utils.GetAndAssertBody[request.IncomingRequest](c, "encReq")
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
	preOrderCancel.SendCancelPreOrderRequest(c, reqData)*/

}
