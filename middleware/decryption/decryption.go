package decryption

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"swallow-channel/Product/Content/common/constant"
	"swallow-channel/Product/Order/common/signature"
	"swallow-channel/Product/transport/request"
	"swallow-channel/Product/transport/response"
	"swallow-channel/config"
	"swallow-channel/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// DecryptAES decrypts the data using AES-CBC and strict PKCS#7 checks.
func DecryptAES(decData, secretKey, vector string) (string, error) {
	key := []byte(secretKey)
	if len(key) != 16 { // keep AES-128 per your contract
		return "", errors.New("key must be 16 bytes")
	}
	iv := []byte(vector)
	if len(iv) != aes.BlockSize {
		return "", errors.New("IV must be 16 bytes")
	}

	// Strict decode
	encrypted, err := decodeBytes(decData)
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}
	if len(encrypted)%aes.BlockSize != 0 {
		return "", errors.New("ciphertext len not multiple of 16")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("cipher init: %w", err)
	}

	dst := make([]byte, len(encrypted)) // dst must be >= src
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(dst, encrypted)

	plain, err := pkcs7UnPadding(dst, aes.BlockSize)
	if err != nil {
		return "", fmt.Errorf("pkcs7: %w", err)
	}
	return string(plain), nil
}

// decodeBytes decodes the custom encoding ('a'...'p' => 0..15) back to bytes.
func decodeBytes(s string) ([]byte, error) {
	const maxCipherLen = 20 << 20 // 4 MiB of encoded chars (tune as needed)
	const allowUpper = false      // set true if you want to accept 'A'...'P'

	// 1) Strip whitespace to be robust against line-wrapped payloads.
	buf := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case ' ', '\n', '\r', '\t':
			continue
		default:
			buf = append(buf, c)
		}
	}

	n := len(buf)
	if n == 0 || n%2 != 0 {
		return nil, fmt.Errorf("invalid ciphertext length: %d", n)
	}
	if n > maxCipherLen {
		return nil, fmt.Errorf("ciphertext too large: %d > %d", n, maxCipherLen)
	}

	out := make([]byte, n/2)
	for i := 0; i < n; i += 2 {
		hi, ok1 := nibble(buf[i], allowUpper)
		lo, ok2 := nibble(buf[i+1], allowUpper)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("invalid ciphertext char at %d or %d", i, i+1)
		}
		out[i/2] = (hi << 4) | lo
	}
	return out, nil
}

func nibble(c byte, allowUpper bool) (uint8, bool) {
	// 'a'..'p' => 0..15
	if c >= 'a' && c <= 'p' {
		return c - 'a', true
	}
	if allowUpper && c >= 'A' && c <= 'P' {
		return c - 'A', true
	}
	return 0, false
}

// pkcs7UnPadding removes the PKCS7 padding from the decrypted data
func pkcs7UnPadding(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, errors.New("invalid block size")
	}
	pad := int(data[len(data)-1])
	if pad == 0 || pad > blockSize || pad > len(data) {
		return nil, errors.New("bad padding length")
	}
	for i := 0; i < pad; i++ {
		if data[len(data)-1-i] != byte(pad) {
			return nil, errors.New("bad padding bytes")
		}
	}
	return data[:len(data)-pad], nil // Remove the padding bytes
}

// decodeKey tries, in order:
// 1) raw ASCII if len(enc)==expectedLen
// 2) hex decode if valid hex and length matches
// 3) base64 decode if valid and length matches
func decodeKey(enc string, expectedLen int) ([]byte, error) {
	// 1) raw ASCII
	if len(enc) == expectedLen {
		return []byte(enc), nil
	}
	// 2) hex decode
	if b, err := hex.DecodeString(enc); err == nil && len(b) == expectedLen {
		return b, nil
	}
	// 3) base64 decode
	if b, err := base64.StdEncoding.DecodeString(enc); err == nil && len(b) == expectedLen {
		return b, nil
	}
	return nil, fmt.Errorf(
		"invalid key encoding: must be ASCII, hex or base64 of %d bytes (got %d chars)",
		expectedLen, len(enc),
	)
}

// DecryptAESString wraps your existing DecryptAES but accepts any of the
// above encodings for key & IV.
func DecryptAESString(encData, keyEnc, ivEnc string) (string, error) {
	key, err := decodeKey(keyEnc, 16)
	if err != nil {
		return "", fmt.Errorf("decode AES key: %w", err)
	}
	iv, err := decodeKey(ivEnc, aes.BlockSize)
	if err != nil {
		return "", fmt.Errorf("decode AES IV: %w", err)
	}
	return DecryptAES(encData, string(key), string(iv))
}

func Decrypt(c *gin.Context, encBody string, creds *config.ChannelCreds, logger *zap.Logger) (string, error) {

	// Decrypt the body using the provided DecryptAES function
	decryptedBody, err := DecryptAESString(encBody, creds.AESKey, creds.AESIV)
	if err != nil {
		logger.Error("Unable to decrypt encRequest", zap.Error(err))
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1198",
				ResultMessage: "Failed to decrypt body",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return "", err
	}

	// Set the decrypted body back into the HTTP request
	c.Request.Body = io.NopCloser(bytes.NewBuffer([]byte(decryptedBody)))
	return decryptedBody, nil
}

// RequestValidationMiddleware is a Gin middleware that decrypts incoming requests
// and encrypts outgoing responses based on the provided secretKey and vector.
func RequestValidationMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Unmarshal JSON body
		encBody, stitchedString, signFromHeader, accountIdFromHeader, err := UnmarshalIncomingRequest(logger, c)
		if err != nil {
			logger.Error("Failed to convert body to string", zap.Error(err))
			return // Stop further execution
		}

		// Verify Signature
		success, err := signature.SignVerification(stitchedString, signFromHeader, logger)
		logger.Info("signature verification", zap.Bool("success", success))

		if err != nil || !success {
			logger.Error("Signature verification failed", zap.Error(err))

			failedSignResponse := response.InvalidSignature{
				Header: response.ResultHeader{
					ResultCode:    "0002",
					ResultMessage: "Wrong Signature",
				},
			}
			c.AbortWithStatusJSON(http.StatusOK, failedSignResponse)
			return // Stop further execution
		}

		// Attempt to decrypt the request body
		logger.Info("Request body verified successfully")

		creds, err := config.GetChannelCreds(accountIdFromHeader)
		if err != nil {
			failedResponse := response.TripErrorResponse{
				Header: response.ResultHeader{
					ResultCode:    "1154",
					ResultMessage: "credentials does not exists",
				},
			}
			c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		}

		decBody, er := Decrypt(c, encBody, creds, logger)
		if er != nil {
			logger.Error("Failed to decrypt body", zap.Error(er))
			failedResponse := response.TripErrorResponse{
				Header: response.ResultHeader{
					ResultCode:    "1198",
					ResultMessage: "Failed to decrypt body",
				},
			}
			c.AbortWithStatusJSON(http.StatusOK, failedResponse)
			return // Stop further execution
		}
		// Replace the decrypted data in the request body
		c.Request.Body = io.NopCloser(bytes.NewBufferString(decBody))
		env := os.Getenv("GO_ENV")
		if env == constant.GoDevEnv {
			logger.Info("Request body decrypted successfully", zap.String("body", decBody))
		}
		// Continue to the next middleware or handler
		c.Next()
	}
}

func UnmarshalIncomingRequest(logger *zap.Logger, c *gin.Context) (string, string, string, string, error) {
	// Ensure the request body exists
	if c.Request.Body == nil {
		logger.Error("Request body is empty")
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1199",
				ResultMessage: "Request body is empty.",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return "", "", "", "", fmt.Errorf("request body is empty")
	}
	BodyObj, err := utils.GetAndAssertBody[request.IncomingRequest](c, "encReq")
	if err != nil {
		// Error response is already sent by the utility function
		logger.Error("Error getting body", zap.Error(err))
		return "", "", "", "", fmt.Errorf("data not found")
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
	var stitchedString string
	if creds != nil {
		if BodyObj.Header.AccountID != creds.AccountID {
			logger.Error("Invalid AccountID")

			invalidAccountResponse := response.InvalidSignature{
				Header: response.ResultHeader{
					ResultCode:    "0003",
					ResultMessage: "Incorrect channel account information",
				},
			}
			c.AbortWithStatusJSON(http.StatusOK, invalidAccountResponse)
			return "", "", "", "", fmt.Errorf("invalid account ID")
		}

		// Generate stitched string
		stitchedString = BodyObj.Header.AccountID +
			BodyObj.Header.ServiceName +
			BodyObj.Header.RequestTime +
			BodyObj.EncryptedBody +
			BodyObj.Header.Version +
			creds.SignKey
	}
	return BodyObj.EncryptedBody, stitchedString, BodyObj.Header.Sign, BodyObj.Header.AccountID, nil
}
