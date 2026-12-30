package security

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenPair struct {
	AccessToken      string
	RefreshToken     string
	RefreshJTI       string
	RefreshExpiresIn time.Duration
}

type TokenManager struct {
	signingKey      []byte
	accessDuration  time.Duration
	refreshDuration time.Duration
	signToken       func(*jwt.Token, []byte) (string, error)
}

type parsedToken struct {
	UserID string
	JTI    string
}

func NewTokenManager(
	signingKey string,
	accessDuration time.Duration,
	refreshDuration time.Duration,
) *TokenManager {
	return &TokenManager{
		signingKey:      []byte(signingKey),
		accessDuration:  accessDuration,
		refreshDuration: refreshDuration,
		signToken: func(token *jwt.Token, key []byte) (string, error) {
			return token.SignedString(key)
		},
	}
}

func (m *TokenManager) GenerateTokenPair(
	userID string,
) (*TokenPair, error) {
	accessToken, err := m.generateAccessToken(userID)
	if err != nil {
		return nil, fmt.Errorf(
			"security: generate access token: %w",
			err,
		)
	}

	refreshToken, refreshJTI, err := m.generateRefreshToken(userID)
	if err != nil {
		return nil, fmt.Errorf(
			"security: generate refresh token: %w",
			err,
		)
	}

	return &TokenPair{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		RefreshJTI:       refreshJTI,
		RefreshExpiresIn: m.refreshDuration,
	}, nil
}

func (m *TokenManager) generateAccessToken(
	userID string,
) (string, error) {
	now := time.Now()

	claims := jwt.MapClaims{
		"sub":  userID,
		"type": "access",
		"iat":  now.Unix(),
		"exp":  now.Add(m.accessDuration).Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return m.signToken(token, m.signingKey)
}

func (m *TokenManager) generateRefreshToken(
	userID string,
) (string, string, error) {
	jti := uuid.NewString()
	now := time.Now()

	claims := jwt.MapClaims{
		"sub":  userID,
		"type": "refresh",
		"jti":  jti,
		"iat":  now.Unix(),
		"exp":  now.Add(m.refreshDuration).Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	tokenString, err := m.signToken(token, m.signingKey)
	if err != nil {
		return "", "", err
	}

	return tokenString, jti, nil
}

func (m *TokenManager) ValidateAccessToken(
	tokenString string,
) (string, error) {
	parsedToken, err := m.parseToken(tokenString, "access")
	if err != nil {
		return "", err
	}
	return parsedToken.UserID, nil
}

func (m *TokenManager) ValidateRefreshToken(
	tokenString string,
) (string, string, error) {
	parsed, err := m.parseToken(
		tokenString,
		"refresh",
	)
	if err != nil {
		return "", "", err
	}

	return parsed.UserID, parsed.JTI, nil
}

func (m *TokenManager) parseToken(
	tokenString string,
	expectedType string,
) (*parsedToken, error) {
	token, err := jwt.Parse(
		tokenString,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf(
					"security: unexpected signing method",
				)
			}

			return m.signingKey, nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"security: parse token: %w",
			err,
		)
	}

	if !token.Valid {
		return nil, fmt.Errorf(
			"security: invalid token",
		)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf(
			"security: invalid token claims",
		)
	}

	tokenType, ok := claims["type"].(string)
	if !ok || tokenType != expectedType {
		return nil, fmt.Errorf(
			"security: invalid token type",
		)
	}

	userID, ok := claims["sub"].(string)
	if !ok || userID == "" {
		return nil, fmt.Errorf(
			"security: token missing subject",
		)
	}

	parsed := &parsedToken{
		UserID: userID,
	}

	if expectedType == "refresh" {
		jti, ok := claims["jti"].(string)
		if !ok || jti == "" {
			return nil, fmt.Errorf(
				"security: refresh token missing jti",
			)
		}

		parsed.JTI = jti
	}

	return parsed, nil
}
