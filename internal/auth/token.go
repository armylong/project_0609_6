package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

type TokenConfig struct {
	SecretKey string `json:"secret_key"`
	Issuer    string `json:"issuer"`
	Expire    int    `json:"expire_hours"`
}

type TokenManager struct {
	config *TokenConfig
}

func NewTokenManager(config *TokenConfig) *TokenManager {
	if config.Expire <= 0 {
		config.Expire = 24
	}
	return &TokenManager{config: config}
}

func (m *TokenManager) GenerateToken(userID, role string) (string, error) {
	if m.config.SecretKey == "" {
		return "", errors.New("密钥未配置")
	}

	now := time.Now()
	expireAt := now.Add(time.Duration(m.config.Expire) * time.Hour)

	header := `{"alg":"HS256","typ":"JWT"}`
	payload := fmt.Sprintf(`{"sub":"%s","role":"%s","iss":"%s","iat":%d,"exp":%d}`,
		userID, role, m.config.Issuer, now.Unix(), expireAt.Unix())

	unsigned := base64Encode(header) + "." + base64Encode(payload)
	signature := m.sign(unsigned)

	return unsigned + "." + signature, nil
}

func (m *TokenManager) ValidateToken(token string) (*TokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("无效的令牌格式")
	}

	unsigned := parts[0] + "." + parts[1]
	expectedSig := m.sign(unsigned)

	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return nil, errors.New("令牌签名无效")
	}

	payload, err := base64Decode(parts[1])
	if err != nil {
		return nil, fmt.Errorf("解析令牌失败: %w", err)
	}

	claims := &TokenClaims{}
	if err := parseJSON(payload, claims); err != nil {
		return nil, fmt.Errorf("解析令牌声明失败: %w", err)
	}

	if time.Unix(claims.ExpiresAt, 0).Before(time.Now()) {
		return nil, errors.New("令牌已过期")
	}

	return claims, nil
}

func (m *TokenManager) RefreshToken(token string) (string, error) {
	claims, err := m.ValidateToken(token)
	if err != nil {
		return "", err
	}

	return m.GenerateToken(claims.Subject, claims.Role)
}

func (m *TokenManager) sign(data string) string {
	mac := hmac.New(sha256.New, []byte(m.config.SecretKey))
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

type TokenClaims struct {
	Subject   string `json:"sub"`
	Role      string `json:"role"`
	Issuer    string `json:"iss"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

func base64Encode(data string) string {
	return hex.EncodeToString([]byte(data))
}

func base64Decode(data string) (string, error) {
	b, err := hex.DecodeString(data)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func parseJSON(data string, v interface{}) error {
	return fmt.Errorf("not implemented")
}
