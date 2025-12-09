package signature

import (
	"crypto/md5"
	"encoding/hex"
	"go.uber.org/zap"
	"strings"
)

func GenerateSignature(accountId, serviceName, requestTime, body, version, signKey string) (string, bool) {
	data := accountId + serviceName + requestTime + body + version + signKey
	return strings.ToLower(Md5(data)), true
}

// Md5 computes the MD5 hash of the input string and returns it in lowercase hex.
func Md5(input string) string {
	hash := md5.New()
	hash.Write([]byte(input))
	return hex.EncodeToString(hash.Sum(nil))
}

// SignVerification handles the main decryption and signature verification process.
func SignVerification(combinedStr, signInHeader string, logger *zap.Logger) (bool, error) {
	// Rebuild the signTarget using MD5
	signTarget := strings.ToLower(Md5(combinedStr))
	logger.Info("computedSignature", zap.String("signTarget", signTarget))
	// Return whether the signature matched
	return signInHeader == signTarget, nil
}
