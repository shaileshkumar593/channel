package encryption

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"swallow-channel/Product/transport/request"
	"swallow-channel/Product/transport/response"
	"swallow-channel/config"
	"swallow-channel/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// EncryptAES encrypts the data using AES CBC mode and applies PKCS7 padding
func EncryptAES(encData, secretKey, vector string) (string, error) {
	// Convert the secretKey to a byte array (AES-128 key, 16 bytes)
	key := []byte(secretKey)
	if len(key) != 16 {
		return "", errors.New("the key length must be 16 bytes (AES-128)")
	}

	// Convert the IV to a byte array (AES CBC mode requires 16-byte IV)
	iv := []byte(vector)
	if len(iv) != 16 {
		return "", errors.New("the IV length must be 16 bytes")
	}

	// Convert the input data to a byte array (UTF-8 encoding)
	data := []byte(encData)

	// Apply PKCS7 padding to the data (AES block size is 16 bytes)
	data = pkcs7Padding(data, aes.BlockSize)

	// Create the AES cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// Create the CBC encryption mode
	blockMode := cipher.NewCBCEncrypter(block, iv)

	// Perform the encryption
	encrypted := make([]byte, len(data))
	blockMode.CryptBlocks(encrypted, data)

	// Convert the encrypted data to custom character encoding
	return encodeBytes(encrypted), nil
}

// PKCS#7 padding (AES block = 16). Safe & branchless-ish, no panics.
func pkcs7Padding(data []byte, blockSize int) []byte {
	// Defensive: PKCS#7 requires 1...blockSize bytes of pad; AES uses 16.
	if blockSize <= 0 {
		blockSize = aes.BlockSize
	}
	pad := blockSize - (len(data) % blockSize)
	if pad == 0 {
		pad = blockSize
	}

	// Allocate once; avoid bytes.Repeat to reduce extra allocs.
	out := make([]byte, len(data)+pad)
	copy(out, data)
	for i := len(data); i < len(out); i++ {
		out[i] = byte(pad)
	}
	return out
}

// encodeBytes encodes each 4-bit nibble to a single char in the custom alphabet:
// 0..15 → 'a'...'p'. (Update the comment: NOT 'a'...'f'.)
func encodeBytes(src []byte) string {
	if len(src) == 0 {
		return ""
	}
	// Pre-size exactly: 2 chars per byte.
	out := make([]byte, len(src)*2)
	for i, b := range src {
		out[2*i] = 'a' + ((b >> 4) & 0x0F) // high nibble → 'a'...'p'
		out[2*i+1] = 'a' + (b & 0x0F)      // low nibble → 'a'...'p'
	}
	return string(out)
}

// decodeKey tries, in order:
// 1) raw ASCII if length matches expectedLen
// 2) hex decoding
// 3) base64 decoding
func decodeKey(enc string, expectedLen int) ([]byte, error) {
	// 1) raw ASCII
	if len(enc) == expectedLen {
		return []byte(enc), nil
	}
	// 2) hex decode (32 hex chars → 16 bytes)
	if b, err := hex.DecodeString(enc); err == nil && len(b) == expectedLen {
		return b, nil
	}
	// 3) base64 decode (24 chars → 16 bytes typically)
	if b, err := base64.StdEncoding.DecodeString(enc); err == nil && len(b) == expectedLen {
		return b, nil
	}
	return nil, fmt.Errorf(
		"invalid key encoding: must be raw ASCII, hex or base64 of %d bytes, got %d chars",
		expectedLen, len(enc),
	)
}

// EncryptAESString replaces your EncryptAESHex and will work with any of the above encodings.
func EncryptAESString(plainData, keyEnc, ivEnc string) (string, error) {
	key, err := decodeKey(keyEnc, 16)
	if err != nil {
		return "", fmt.Errorf("decode AES key: %w", err)
	}
	iv, err := decodeKey(ivEnc, aes.BlockSize)
	if err != nil {
		return "", fmt.Errorf("decode AES IV: %w", err)
	}
	// call your existing function, which expects raw 16-byte strings
	return EncryptAES(plainData, string(key), string(iv))
}

func Encrypt(c *gin.Context, respBody string, creds *config.ChannelCreds, logger *zap.Logger) (string, error) {
	// Encrypt the response body using EncryptAES function
	encryptedBody, err := EncryptAESString(respBody, creds.AESKey, creds.AESIV)
	if err != nil {
		logger.Error("Unable to encrypt response body", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1104",
				ResultMessage: "Internal Server Error",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return "", err
	}

	// No additional encoding needed as EncryptAES already encodes the encrypted data
	c.Request.Body = io.NopCloser(bytes.NewBuffer([]byte(encryptedBody)))
	return encryptedBody, nil
}

func EncryptResponseBody(c *gin.Context, resp any, logger *zap.Logger) {
	// Convert the resp to a map for dynamic handling
	var responseMap map[string]interface{}
	if respBytes, err := json.Marshal(resp); err == nil {
		if err := json.Unmarshal(respBytes, &responseMap); err != nil {
			logger.Error("Failed to unmarshal resp to map", zap.Error(err))
			failedResponse := response.TripErrorResponse{
				Header: response.ResultHeader{
					ResultCode:    "1104",
					ResultMessage: "Internal Server Error",
				},
			}
			c.AbortWithStatusJSON(http.StatusOK, failedResponse)
			return
		}
	} else {
		logger.Error("Failed to marshal resp to JSON", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1104",
				ResultMessage: "Internal Server Error",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return
	}

	// Extract the header and body fields
	headerInterface, hasHeader := responseMap["header"]
	body, hasBody := responseMap["body"]

	if !hasHeader || !hasBody {
		logger.Error("Response is missing required fields: header or body")
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1104",
				ResultMessage: "Internal Server Error",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return
	}

	// Convert header to the correct type
	headerBytes, err := json.Marshal(headerInterface)
	if err != nil {
		logger.Error("Failed to marshal header to JSON", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1104",
				ResultMessage: "Internal Server Error",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return
	}

	var header response.ResultHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		logger.Error("Failed to unmarshal header to ResultHeader", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1104",
				ResultMessage: "Internal Server Error",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return
	}

	// Marshal the body content to JSON
	bodyContent, err := json.Marshal(body)
	if err != nil {
		logger.Error("Failed to marshal resp body", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1104",
				ResultMessage: "Internal Server Error",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return
	}

	BodyObj, err := utils.GetAndAssertBody[request.IncomingRequest](c, "encReq")
	if err != nil {
		// Error response is already sent by the utility function
		logger.Error("Error getting body", zap.Error(err))
	}

	creds, err := config.GetChannelCreds(BodyObj.Header.AccountID)
	if err != nil {
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1154",
				ResultMessage: "credentials does not exists",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
	}

	// Encrypt the body content
	encryptedBody, err := Encrypt(c, string(bodyContent), creds, logger)
	if err != nil {
		logger.Error("Failed to encrypt resp body", zap.Error(err))
		return // Error already handled in Encrypt function
	}

	// Construct the final response with the encrypted body
	finalResponse := response.EncryptedResponse{
		Header: header,
		Body:   encryptedBody,
	}

	// Send the final encrypted response
	c.JSON(http.StatusOK, finalResponse)
}

func EncryptOutgoingBody(c *gin.Context, resp any, creds *config.ChannelCreds) (string, error) {
	logger, _ := c.MustGet("logger").(*zap.Logger)

	// Marshal the body content to JSON
	bodyContent, err := json.Marshal(resp)
	if err != nil {
		logger.Error("Failed to marshal resp body", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1104",
				ResultMessage: "Internal Server Error",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return "", err
	}

	// Encrypt the body content
	encryptedBody, err := Encrypt(c, string(bodyContent), creds, logger)
	if err != nil {
		logger.Error("Failed to encrypt resp body", zap.Error(err))
		return "", err // Error already handled in Encrypt function
	}
	return encryptedBody, nil

}
