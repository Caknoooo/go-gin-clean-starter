package token

import (
	"fmt"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/domain"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/httpx"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

var (
	_ application.TokenManager  = (*JWT)(nil)
	_ httpx.AccessTokenVerifier = (*JWT)(nil)
)

type JWT struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

type payload struct {
	UserID            string `json:"user_id"`
	Role              string `json:"role,omitempty"`
	TokenType         string `json:"token_type"`
	CredentialVersion string `json:"credential_version,omitempty"`
	jwt.RegisteredClaims
}

func NewJWT(cfg config.JWT) *JWT {
	return &JWT{secret: []byte(cfg.Secret), issuer: cfg.Issuer, ttl: cfg.AccessTTL}
}

func (j *JWT) Issue(claims domain.Claims) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, payload{
		UserID:            claims.UserID.String(),
		Role:              claims.Role,
		TokenType:         string(claims.Purpose),
		CredentialVersion: claims.CredentialVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.ttl)),
		},
	}).SignedString(j.secret)
}

func (j *JWT) Verify(token string, purpose domain.Purpose) (domain.Claims, error) {
	var claims payload
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) {
		return j.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return domain.Claims{}, err
	}
	if claims.TokenType != string(purpose) {
		return domain.Claims{}, fmt.Errorf("unexpected token type %q", claims.TokenType)
	}
	if !claims.VerifyIssuer(j.issuer, true) {
		return domain.Claims{}, fmt.Errorf("unexpected token issuer %q", claims.Issuer)
	}
	if claims.ExpiresAt == nil {
		return domain.Claims{}, fmt.Errorf("token has no expiry")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return domain.Claims{}, err
	}
	return domain.Claims{
		UserID:            userID,
		Role:              claims.Role,
		Purpose:           purpose,
		CredentialVersion: claims.CredentialVersion,
	}, nil
}

func (j *JWT) VerifyAccessToken(token string) (httpx.Principal, error) {
	claims, err := j.Verify(token, domain.PurposeAccess)
	if err != nil {
		return httpx.Principal{}, err
	}
	return httpx.Principal{UserID: claims.UserID.String(), Role: claims.Role}, nil
}
