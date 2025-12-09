package syncSignature

import (
	"crypto/md5"
	"encoding/hex"
)

// follows instructions are per trip document

// GenerateSignature generates an MD5 syncSignature from the given parameters
func GenerateSignature(accountId, encryptedBody, sequenceId, signKey string) (string, bool) {
	data := accountId + encryptedBody + sequenceId + signKey
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:]), true
}
