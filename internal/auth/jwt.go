package auth

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	secret string
	expire time.Duration
}

func NewJWTService(secret string, expire time.Duration) *JWTService {
	return &JWTService{secret: secret, expire: expire}
}

func (s *JWTService) GenerateToken(userID int) (string, error) {
	jtiBytes := make([]byte, 16)
	if _, err := rand.Read(jtiBytes); err != nil {
		return "", err
	}
	jti := hex.EncodeToString(jtiBytes)

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(s.expire).Unix(),
		"jti":     jti,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secret))
}

func (s *JWTService) VerifyToken(token string) (*jwt.Token, error) {
	return jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenInvalidSubject
		}
		return []byte(s.secret), nil
	})
}
