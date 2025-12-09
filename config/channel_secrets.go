package config

import (
	"crypto/aes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"swallow-channel/Product/Content/common/constant"

	"go.uber.org/zap"
)

// LoadAllChannelCreds fetches the single JSON blob from Secret Manager
// (env‐aware) and unmarshal it into an in-memory map.
// Call this once at startup, and again *after* you push a new version.
func LoadAllChannelCreds(logger *zap.Logger) {
	credsMu.Lock()
	defer credsMu.Unlock()

	env := os.Getenv("GO_ENV")
	if env == "" {
		env = constant.GoDevEnv
		logger.Warn("GO_ENV not set, defaulting to 'dev'")
	}

	secretKey := "ALL_CHANNELS_CREDS_" + strings.ToUpper(env)
	raw := GetSecretJSONOrEnv(secretKey, true, logger)
	fresh := make(map[string]*ChannelCreds)
	if err := json.Unmarshal(raw, &fresh); err != nil {
		logger.Fatal("invalid JSON in channel creds secret", zap.Error(err))
	}

	channelCredsMap = fresh
	logger.Info("✅ Loaded channel credentials", zap.Int("count", len(fresh)))
}

// GenerateChannelCreds generates a new account ID and keys for a given channel name.
// It does NOT modify any global state or maps.
func GenerateChannelCreds(channelName string, logger *zap.Logger) (*ChannelCreds, error) {
	// 1) Unique 16-hex-char account ID
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return nil, fmt.Errorf("failed to generate account ID: %w", err)
	}
	accountID := hex.EncodeToString(buf)

	// 2) Raw key bytes: HMAC-SHA256 (32), AES-128 (16), IV (16)
	signKey := make([]byte, 32)
	aesKey := make([]byte, 16)
	aesIV := make([]byte, aes.BlockSize)
	for _, b := range [][]byte{signKey, aesKey, aesIV} {
		if _, err := rand.Read(b); err != nil {
			return nil, fmt.Errorf("failed to generate key bytes: %w", err)
		}
	}
	keyHex := hex.EncodeToString(aesKey)
	ivHex := hex.EncodeToString(aesIV)

	data := ChannelCreds{
		AccountID:   accountID,
		ChannelName: channelName,
		SignKey:     base64.StdEncoding.EncodeToString(signKey),
		AESKey:      keyHex,
		AESIV:       ivHex,
	}

	logger.Info("generated data", zap.Any("ChannelCreds", data))
	// 3) Base64 encode
	return &data, nil
}
