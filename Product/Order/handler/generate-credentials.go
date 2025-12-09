package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"swallow-channel/Product/Content/common/constant"
	"swallow-channel/utils"
	"time"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	smpb "cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"swallow-channel/config"
)

// GenerateCredsRequest only needs the channel name.
type GenerateCredsRequest struct {
	ChannelName string `json:"channelCode" binding:"required"`
}

// GenerateCredsResponse returns the newly generated credentials.
type GenerateCredsResponse struct {
	AccountID   string `json:"accountId"`
	ChannelName string `json:"channelName"`
	SignKey     string `json:"signKey"`
	AESKey      string `json:"aesKey"`
	AESIV       string `json:"aesIv"`
}

func GenerateCredentialsHandler(c *gin.Context) {
	logger, _ := c.MustGet("logger").(*zap.Logger)

	// 1) Bind and validate payload
	var req GenerateCredsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("invalid request payload", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "channel_name is required"})
		return
	}

	// 2) Determine secret name based on GO_ENV
	env := os.Getenv("GO_ENV")
	if env == "" {
		env = constant.GoDevEnv
	}
	secretKeyName := "ALL_CHANNELS_CREDS_" + strings.ToUpper(env)

	// 3) Fetch existing credentials JSON
	raw := config.GetSecretJSONOrEnv(secretKeyName, true, logger)
	logger.Info("existing credentials", zap.Any("raw", raw))

	// 4) Unmarshal into a local map
	credsMap := make(map[string]*config.ChannelCreds)
	if err := json.Unmarshal(raw, &credsMap); err != nil {
		logger.Error("invalid existing creds JSON", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	logger.Info("existing credentials after unmarshalling", zap.Any("creds", credsMap))

	// 5) Check if this channel already exists
	for _, v := range credsMap {
		if v.ChannelName == req.ChannelName {
			logger.Info("channel name already exists", zap.Any("channel_name", req.ChannelName))
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{
				"error":       "channel_name already exists",
				"accountId":   v.AccountID,
				"channelName": v.ChannelName,
				"signKey":     v.SignKey,
				"aesKey":      v.AESKey,
				"aesIv":       v.AESIV,
			})
			return
		}
	}
	// 6) Generate new credentials (accountID + keys)
	newCreds, err := config.GenerateChannelCreds(req.ChannelName, logger)
	if err != nil {
		logger.Error("failed to generate new credentials", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	// make key in following format, to be used in notify callback
	credsKey := newCreds.AccountID + "_" + req.ChannelName
	// 7) Insert the new entry into the map
	credsMap[credsKey] = newCreds

	// 8) Marshal the updated map back to JSON
	updatedJSON, err := json.Marshal(credsMap)
	if err != nil {
		logger.Error("failed to marshal updated creds", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	// 9) Push a new secret version
	smClient, err := secretmanager.NewClient(c.Request.Context())
	if err != nil {
		logger.Error("failed to create Secret Manager client", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	defer smClient.Close()

	projectNum := config.GetProjectNumber(context.Background(), logger)
	parent := fmt.Sprintf("projects/%s/secrets/%s", projectNum, secretKeyName)
	addReq := &smpb.AddSecretVersionRequest{
		Parent:  parent,
		Payload: &smpb.SecretPayload{Data: updatedJSON},
	}
	if _, err := smClient.AddSecretVersion(c.Request.Context(), addReq); err != nil {
		logger.Error("failed to add secret version", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	// 10 Hot-reload the in-memory map so later requests see the new entry
	config.LoadAllChannelCreds(logger)

	// 11) Return the newly generated credentials
	c.JSON(http.StatusOK, GenerateCredsResponse{
		AccountID:   newCreds.AccountID,
		ChannelName: newCreds.ChannelName,
		SignKey:     newCreds.SignKey,
		AESKey:      newCreds.AESKey,
		AESIV:       newCreds.AESIV,
	})

	// 12) Trigger a graceful restart in 200 ms so response flushes, an auto reload process to be able to read new data
	go func() {
		time.Sleep(200 * time.Millisecond)
		utils.TriggerProcessRestart(logger) // logs + os.Exit(1)
	}()
}
