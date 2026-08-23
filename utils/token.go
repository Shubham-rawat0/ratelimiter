package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	secret = []byte(os.Getenv("TOKEN_SECRET"))
)

func GenerateToken(userID uuid.UUID) string {
	expiry := time.Now().Add(30 * 24 * time.Hour).Unix()

	// UUID string + expiry
	payload := userID.String() + ":" + strconv.FormatInt(expiry, 10)

	// Create HMAC signature
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(payload))
	signature := mac.Sum(nil)

	// Encode payload and signature
	encodedPayload := base64.RawURLEncoding.EncodeToString(
		[]byte(payload),
	)

	encodedSignature := base64.RawURLEncoding.EncodeToString(
		signature,
	)

	return encodedPayload + "." + encodedSignature
}

func VerifyToken(token string) (uuid.UUID, error) {
	// Split: payload.signature
	parts := strings.Split(token, ".")

	if len(parts) != 2 {
		return uuid.Nil, fmt.Errorf("invalid token format")
	}

	// Decode payload
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid payload: %w", err)
	}

	// Decode signature
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid signature encoding: %w", err)
	}

	// Generate expected signature from payload
	mac := hmac.New(sha256.New, secret)
	mac.Write(payloadBytes)

	expectedSignature := mac.Sum(nil)

	// Compare signatures securely
	if !hmac.Equal(signature, expectedSignature) {
		return uuid.Nil, fmt.Errorf("invalid token signature")
	}

	// payload = UUID:expiry
	payloadParts := strings.Split(string(payloadBytes), ":")

	if len(payloadParts) != 2 {
		return uuid.Nil, fmt.Errorf("invalid token payload")
	}

	// Parse UUID
	userID, err := uuid.Parse(payloadParts[0])
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID: %w", err)
	}

	// Parse expiry
	expiry, err := strconv.ParseInt(payloadParts[1], 10, 64)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid expiry: %w", err)
	}

	// Check expiry
	if time.Now().Unix() >= expiry {
		return uuid.Nil, fmt.Errorf("token expired")
	}

	return userID, nil
}