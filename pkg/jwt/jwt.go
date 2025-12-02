package jwt

import (
	"context"
	"errors"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID string `json:"uid"`
	Role   string `json:"role"`
	jwtlib.RegisteredClaims
}

type Manager interface {
	GenerateAccessToken(ctx context.Context, userID, role string) (token string, exp time.Time, err error)
	GenerateRefreshToken(ctx context.Context, userID string) (token string, err error)
	Validate(ctx context.Context, token string) (*Claims, error)
}

type ManagerImpl struct {
	secret        []byte
	accessTTL     time.Duration
	refreshTokenTTL time.Duration
}

func NewManager(secret string, accessTTL, refreshTTL time.Duration) *ManagerImpl {
	return &ManagerImpl{secret: []byte(secret), accessTTL: accessTTL, refreshTokenTTL: refreshTTL}
}

func (m *ManagerImpl) GenerateAccessToken(_ context.Context, userID, role string) (string, time.Time, error) {
	exp := time.Now().Add(m.accessTTL)
	claims := &Claims{UserID: userID, Role: role, RegisteredClaims: jwtlib.RegisteredClaims{ExpiresAt: jwtlib.NewNumericDate(exp)}}
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
	ss, err := token.SignedString(m.secret)
	return ss, exp, err
}

func (m *ManagerImpl) GenerateRefreshToken(_ context.Context, userID string) (string, error) {
	exp := time.Now().Add(m.refreshTokenTTL)
	claims := &Claims{UserID: userID, RegisteredClaims: jwtlib.RegisteredClaims{ExpiresAt: jwtlib.NewNumericDate(exp), Issuer: "refresh"}}
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

func (m *ManagerImpl) Validate(_ context.Context, token string) (*Claims, error) {
	parsed, err := jwtlib.ParseWithClaims(token, &Claims{}, func(t *jwtlib.Token) (interface{}, error) {
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, errors.New("invalid claims")
	}
	return claims, nil
}
