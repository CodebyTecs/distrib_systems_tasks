package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type TokenService struct {
	secret []byte
}

type tokenHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type tokenClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
	Iat    int64  `json:"iat"`
}

func NewTokenService(secret string) *TokenService {
	return &TokenService{secret: []byte(secret)}
}

func (s *TokenService) Generate(userID string, role domain.Role) (string, error) {
	headerBytes, err := json.Marshal(tokenHeader{Alg: "HS256", Typ: "JWT"})
	if err != nil {
		return "", err
	}

	now := time.Now().UTC()
	claimsBytes, err := json.Marshal(tokenClaims{
		UserID: userID,
		Role:   string(role),
		Iat:    now.Unix(),
		Exp:    now.Add(24 * time.Hour).Unix(),
	})
	if err != nil {
		return "", err
	}

	headerPart := base64.RawURLEncoding.EncodeToString(headerBytes)
	claimsPart := base64.RawURLEncoding.EncodeToString(claimsBytes)
	signingInput := headerPart + "." + claimsPart

	signature := s.sign(signingInput)
	signaturePart := base64.RawURLEncoding.EncodeToString(signature)

	return signingInput + "." + signaturePart, nil
}

func (s *TokenService) Parse(token string) (string, domain.Role, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", "", errors.New("invalid token format")
	}

	signingInput := parts[0] + "." + parts[1]
	receivedSignature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return "", "", errors.New("invalid token signature")
	}

	expectedSignature := s.sign(signingInput)
	if !hmac.Equal(receivedSignature, expectedSignature) {
		return "", "", errors.New("invalid token signature")
	}

	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", "", errors.New("invalid token claims")
	}

	var claims tokenClaims
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return "", "", errors.New("invalid token claims")
	}

	if claims.UserID == "" {
		return "", "", errors.New("user id is required")
	}
	if claims.Role != string(domain.RoleAdmin) && claims.Role != string(domain.RoleUser) {
		return "", "", errors.New("invalid role")
	}
	if claims.Exp <= time.Now().UTC().Unix() {
		return "", "", errors.New("token is expired")
	}

	return claims.UserID, domain.Role(claims.Role), nil
}

func (s *TokenService) sign(input string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(input))
	return mac.Sum(nil)
}

func ParseBearerToken(headerValue string) (string, error) {
	parts := strings.SplitN(headerValue, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", fmt.Errorf("invalid authorization header")
	}
	if strings.TrimSpace(parts[1]) == "" {
		return "", fmt.Errorf("empty token")
	}
	return strings.TrimSpace(parts[1]), nil
}
