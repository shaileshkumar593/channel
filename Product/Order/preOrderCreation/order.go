package preOrderCreation

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"swallow-channel/Product/transport/request"
	"swallow-channel/Product/transport/response"
	"swallow-channel/config"
	"swallow-channel/interservice/sender/order"
	"swallow-channel/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Todo: This function only handles incoming request. we need a function that will handle the response coming from Yanolja
// through a communication layer like GRPC or message queue

// CreatePreOrder Create pre-order handler
func CreatePreOrder(c *gin.Context) {
	// Retrieve the logger from context (passed by middleware)
	logger, _ := c.MustGet("logger").(*zap.Logger)
	logger.Info("Request received in Create Pre-order API")
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	// Bind the req JSON into the PreOrderRequest struct

	var req PreorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Invalid req body", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1110",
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

	// Romanize contact names (in-place) for downstream systems.
	for i := range req.Contacts {
		req.Contacts[i].Name = utils.AppendRomanizedOnce(req.Contacts[i].Name)
	}

	accountId := bodyObj.Header.AccountID

	creds, err := config.GetChannelCreds(accountId)
	if err != nil {
		utils.RespondWithError(c, "1110", err.Error(), logger)
	}

	for i := range req.Items {
		if strings.TrimSpace(req.Items[i].DistributionChannel) == "" {
			logger.Warn("distribution channel name is empty, assigning based on accountId", zap.String("accountId", accountId))
			if creds != nil {
				logger.Info("assigning channel name", zap.String("channel name", creds.ChannelName))
				req.Items[i].DistributionChannel = creds.ChannelName
			}
		}
	}
	// 7. Re-marshal the *modified* PreorderRequest as the decrypted payload
	decryptedBytes, err := json.Marshal(req)
	if err != nil {
		logger.Error("failed to marshal updated request", zap.Error(err))
		utils.RespondWithError(c, "1110", err.Error(), logger)
		return
	}
	// replace c.Request.Body so any future reader sees the updated JSON
	c.Request.Body = io.NopCloser(bytes.NewBuffer(decryptedBytes))

	reqData := request.SwallowRequest{
		Header: request.SwallowHeader{
			ServiceName: bodyObj.Header.ServiceName,
			RequestTime: bodyObj.Header.RequestTime,
		},
		DecryptedBody: string(decryptedBytes),
	}
	logger.Info("reqData", zap.Any("reqData", reqData))

	order.SendOrderRequestToSwallow(c, reqData)
}
