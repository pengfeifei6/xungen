package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/local/pdd-detection-backend/internal/model"
)

type TokenManager struct {
	secret []byte
	expire time.Duration
}

type Claims struct {
	UserID uint64 `json:"userId"`
	OpenID string `json:"openid"`
	jwt.RegisteredClaims
}

func NewTokenManager(secret string, expire time.Duration) *TokenManager {
	return &TokenManager{
		secret: []byte(secret),
		expire: expire,
	}
}

func (m *TokenManager) Sign(user *model.User) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: user.ID,
		OpenID: user.OpenID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(user.ID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.expire)),
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *TokenManager) Verify(tokenText string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenText, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unsupported token signing method")
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
