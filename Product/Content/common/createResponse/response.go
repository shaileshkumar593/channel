package createResponse

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"io"
	"net/http"
	"swallow-channel/Product/Content/common/constant"
	"swallow-channel/Product/Content/common/guid"
	"swallow-channel/Product/Content/common/syncSignature"
	"swallow-channel/Product/Content/image/imageResponse"
	"swallow-channel/Product/transport/response"
	"swallow-channel/config"
)

func MakeSyncResponse(c *gin.Context, body string) *response.SyncResponse {
	logger, _ := c.MustGet("logger").(*zap.Logger)
	logger.Info("Request received in MakeSyncResponse")
	// Assign required values
	accountId := config.AccountID
	signKey := config.SignKey
	sequenceId, _ := guid.GetSequenceID()
	contentType := constant.ContentType

	// Generate the signature using the existing GenerateSignature function
	generateSignature, ok := syncSignature.GenerateSignature(accountId, body, sequenceId, signKey)
	if !ok {
		logger.Error("Failed to generate signature")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate signature"})
		return nil
	}

	// Create the header
	header := response.SyncHeader{
		SequenceId:    sequenceId,
		ContentType:   contentType,
		AccountId:     accountId,
		Authorization: generateSignature,
	}

	// Create the final NotifyResponse
	encryptedResponse := response.SyncResponse{
		Header: header,
		Body:   body,
	}

	logger.Info("Final SyncResponse", zap.Any("finalSyncResponse", encryptedResponse))
	return &encryptedResponse
}

func SendImageSyncRequestToTrip(finalRequestBody interface{}, logger *zap.Logger) string {

	logger.Info("Request received in Sync SendImageSyncRequestToTrip")

	url := config.ImageSyncURL

	// Marshal the final imageResponse body to JSON
	requestBody, err := json.Marshal(finalRequestBody)
	if err != nil {
		logger.Error("Failed to marshal final imageResponse body", zap.Error(err))
		return constant.NullString
	}
	logger.Info("Final Response Body sent to Trip", zap.Any("finalSyncResponseBody", string(requestBody)))

	// Send the HTTP request and get the imageResponse
	resp, err := sendRequest(url, requestBody, logger)
	if err != nil {
		logger.Error("Failed to send HTTP request", zap.Error(err))
		return constant.NullString
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			logger.Error("Failed to close imageResponse body", zap.Error(err))
		}
	}()

	// Process the imageResponse and return the updated payload
	return processImageResponse(resp, logger)
}

// sendRequest sends an HTTP POST request to the specified URL.
func sendRequest(url string, requestBody []byte, logger *zap.Logger) (*http.Response, error) {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		logger.Error("Failed to create new HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to create HTTP request: %v", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("Failed to send HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to send HTTP request: %v", err)
	}

	return resp, nil
}

func processImageResponse(resp *http.Response, logger *zap.Logger) string {
	// Read the response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Error("Failed to read response body", zap.Error(err))
		return constant.NullString
	}

	logger.Info("Response from trip server",
		zap.Int("status_code", resp.StatusCode),
		zap.String("response_body", string(respBody)),
	)
	if resp.StatusCode == http.StatusOK {
		// Check if the response contains the "data" field
		var rawResponse imageResponse.TripImageResponse
		if err := json.Unmarshal(respBody, &rawResponse); err == nil {
			return rawResponse.Data.TripImageID
		}
	}

	logger.Error("Invalid response format or missing data field")
	return constant.NullString // Return empty payload if response is invalid
}

func SendContentSyncRequestToTrip(caller string, finalRequestBody interface{}, logger *zap.Logger) bool {
	logger.Info("Request received in SendContentSyncRequestToTrip")
	var url string
	switch caller {
	case constant.ProductSyncMessage:
		url = config.ProductSyncURL
	case constant.PackageSyncMessage:
		url = config.PackageSyncURL
	}
	// Marshal the final imageResponse body to JSON
	requestBody, err := json.Marshal(finalRequestBody)
	if err != nil {
		logger.Error("Failed to marshal final imageResponse body", zap.Error(err))
		return false
	}
	logger.Info("Final Response Body sent to Trip", zap.Any("finalSyncResponseBody", string(requestBody)))

	// Send the HTTP request and get the imageResponse
	resp, err := sendRequest(url, requestBody, logger)
	if err != nil {
		logger.Error("Failed to send HTTP request", zap.Error(err))
		return false
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			logger.Error("Failed to close imageResponse body", zap.Error(err))
		}
	}()

	if resp.StatusCode == http.StatusOK {
		return true

	}
	return false
}
