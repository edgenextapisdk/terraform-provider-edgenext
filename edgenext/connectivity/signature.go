package connectivity

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"
)

// signPayload creates the timestamp and signature used by the AKSK APIs.
// The format is shared by the ECS client and the CDN/SSL API client.
func signPayload(secretKey string, payload []byte) (string, string) {
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	key := fmt.Sprintf("%s-%s", secretKey, timestamp)

	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write(payload)

	return timestamp, base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func signedAuthHeaders(accessKey, timestamp, signature string) map[string]string {
	return map[string]string{
		"Authorization":      fmt.Sprintf("Bearer %s", accessKey),
		"Edgenext-Timestamp": timestamp,
		"Signature":          signature,
	}
}
