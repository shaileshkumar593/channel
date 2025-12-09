package createResponse

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"swallow-channel/Product/Order/common/signature"
	"swallow-channel/Product/transport/request"
	"swallow-channel/Product/transport/response"
	"swallow-channel/config"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// MakeNotifyResponse generates the header and combines it with the encrypted body and sends to server
func MakeNotifyResponse(c *gin.Context, name string, body string) response.NotifyResponse {
	logger, _ := c.MustGet("logger").(*zap.Logger)
	logger.Info("Request received in MakeNotifyResponse")

	// Assign required values
	accountId := config.AccountID
	serviceName := name
	version := "1.0"
	signKey := config.SignKey

	// Generate the current time in the required format
	requestTime := time.Now().Format("2006-01-02 15:04:05")

	// Generate the signature using the existing GenerateSignature function
	generateSignature, ok := signature.GenerateSignature(accountId, serviceName, requestTime, body, version, signKey)
	if !ok {
		logger.Error("Failed to generate signature")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate signature"})
		return response.NotifyResponse{} // Return an empty response on error
	}

	// Create the header
	header := response.NotifyHeader{
		AccountId:   accountId,
		ServiceName: serviceName,
		RequestTime: requestTime,
		Version:     version,
		Sign:        generateSignature,
	}

	// Create the final NotifyResponse with the raw body
	notifyResponse := response.NotifyResponse{
		Header: header,
		Body:   body, // Directly use the body string without marshaling
	}
	logger.Info("notify response", zap.Any("notifyResponse", notifyResponse))
	return notifyResponse
}

// SendFinalResponse sends the final response to the specified URL.
func SendFinalResponse(c *gin.Context, channelURL string, finalResponseBody interface{}, logger *zap.Logger) {
	logger.Info("Request received in SendFinalResponse")

	// Define the URL
	url := channelURL

	// Marshal the final response body to JSON
	requestBody, err := json.Marshal(finalResponseBody)
	if err != nil {
		logger.Error("Failed to marshal final response body", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("failed to marshal final response body: %v", err)})
		return
	}

	// Create a new HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		logger.Error("Failed to create new HTTP request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("failed to create HTTP request: %v", err)})
		return
	}

	// Send the HTTP request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("Failed to send HTTP request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("failed to send HTTP request: %v", err)})
		return
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			logger.Error("Failed to close response body", zap.Error(err))
		}
	}()

	// Read the response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Error("Failed to read response body", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("failed to read response body: %v", err)})
		return
	}

	// Log the response
	logger.Info("Response from trip server",
		zap.Int("status_code", resp.StatusCode),
		zap.String("response_body", string(respBody)),
	)

	// Parse the response body into TripServerResponse
	var serverResponse response.TripServerResponse
	if err := json.Unmarshal(respBody, &serverResponse); err != nil {
		logger.Error("Failed to parse response body", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse response from server"})
		return
	}

	// Determine the response status based on ResultCode
	if serverResponse.Header.ResultCode == "0000" {
		logger.Info("External server returned success",
			zap.String("result_code", serverResponse.Header.ResultCode),
			zap.String("result_message", serverResponse.Header.ResultMessage),
		)
		// Return standardized success response
		c.JSON(http.StatusOK, gin.H{"message": serverResponse.Header.ResultMessage})
		return
	}

	logger.Error("External server returned error",
		zap.String("result_code", serverResponse.Header.ResultCode),
		zap.String("result_message", serverResponse.Header.ResultMessage),
	)

	// Return standardized error response
	c.JSON(http.StatusBadRequest, gin.H{"message": serverResponse.Header.ResultMessage})
}

func ChooseChannelOrderNotifyURL(notifyRequest request.NotifyRequest, logger *zap.Logger) string {
	channelPartnerCode := strings.ToUpper(notifyRequest.TripResp.Order.PartnerOrderChannelCode)
	logger.Info("Channel partner code", zap.String("channel_partner_code", channelPartnerCode))
	switch channelPartnerCode {
	case "GGT_EVERLAND":
		return config.EverlandOrderNotifyURL
	case "XCW", "BSTD", "XCD", "YCD", "QT2B":
		return config.TripOrderNotifyURL
	case "GLOBALTIX":
		return config.GlobalTixOrderNotifyURL

	case "":
		return config.TripOrderNotifyURL

	default:
		logger.Error(fmt.Sprintf("Unknown channel partner %s", channelPartnerCode))

	}
	return ""
}
