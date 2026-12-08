package utils

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateVerifyToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}