package service

import (
	"context"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type TokenClaims struct {
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func GenerateJWT(userID uint64) (string, string, error) {

	jwtSecret := os.Getenv("JWT_SECRET")

	accessClaims := TokenClaims{
		TokenType: "access_token",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(userID, 10),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)

	tokenString, err := token.SignedString([]byte(jwtSecret))

	if err != nil {
		return "", "", err
	}

	refreshClaims := TokenClaims{
		TokenType: "refresh_token",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "goBlog",
			ID:        uuid.NewString(),
			Subject:   strconv.FormatUint(userID, 10),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
		},
	}

	refresh := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)

	refreshString, err := refresh.SignedString([]byte(jwtSecret))

	if err != nil {
		return "", "", err
	}

	return tokenString, refreshString, nil
}

func GenerateNewAccessToken(userId uint64) (string, error) {

	claims := TokenClaims{

		TokenType: "access_token",

		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(userId, 10),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 15)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	accessToken, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	if err != nil {
		return "", err
	}

	return accessToken, nil

}

func ValidateRefreshToken(refreshToken string) (string, error) {
	claims := &TokenClaims{}

	token, err := jwt.ParseWithClaims(
		refreshToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("invalid signing method")
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		},
	)

	if err != nil {
		return "", errors.New("invalid refresh_token")
	}

	if !token.Valid {
		return "", errors.New("invalid refresh_token")
	}

	if claims.TokenType != "refresh_token" {
		return "", errors.New("invalid token type")
	}

	return claims.Subject, nil
}

func getRefreshTokeValues(refreshToken string) (map[string]string, error) {

	claims := &TokenClaims{}

	token, err := jwt.ParseWithClaims(
		refreshToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("invalid signing method")
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		},
	)

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token'")
	}

	if claims.TokenType != "refresh_token" {
		return nil, errors.New("invalid token type")
	}

	if claims.IssuedAt == nil || claims.ExpiresAt == nil {
		return nil, errors.New("invalid token dates")
	}

	tokenValues := map[string]string{
		"TokenIssuer": claims.Issuer,
		"TokenID":     claims.ID,
		"TokenKey":    refreshToken,
		"TokenType":   claims.TokenType,
		"Subject":     claims.Subject,
		"IssuedAt":    claims.IssuedAt.Format(time.RFC3339),
		"ExpiresAt":   claims.ExpiresAt.Format(time.RFC3339),
	}

	return tokenValues, nil
}

var ErrInvalidToken = errors.New("invalid token")
var ErrInvalidTokenID = errors.New("invalid token_id")
var ErrInvalidTokenIssuer = errors.New("invalid token_issuer")

func IsTokenRevoked(ctx context.Context, refreshToken string, redisClient *redis.Client) (bool, error) {

	tokenValues, err := getRefreshTokeValues(refreshToken)

	if err != nil {
		return false, ErrInvalidToken
	}

	tokenId := tokenValues["TokenID"]
	tokenIssuer := tokenValues["TokenIssuer"]

	if tokenId == "" {
		return false, ErrInvalidTokenID
	}

	if tokenIssuer != "goBlog" {
		return false, ErrInvalidTokenIssuer
	}

	exists, err := redisClient.Exists(
		ctx,
		tokenValues["TokenID"]+":"+tokenValues["TokenIssuer"],
	).Result()

	if err != nil {
		return false, err
	}

	if exists == 1 {
		return true, nil
	}

	return false, nil
}

func RevokeRefreshToken(ctx context.Context, refreshToken string, redisClient *redis.Client) error {

	tokenValues, err := getRefreshTokeValues(refreshToken)

	if err != nil {
		return err
	}

	expiration, err := time.Parse(time.RFC3339, tokenValues["ExpiresAt"])

	if err != nil {
		return err
	}

	duration := time.Until(expiration)

	return redisClient.Set(
		ctx,
		tokenValues["TokenID"]+":"+tokenValues["TokenIssuer"],
		tokenValues["TokenKey"],
		duration,
	).Err()
}

func GetUserIDByAccessToken(accessToken string) (uint64, error) {

	claims := &TokenClaims{}

	token, err := jwt.ParseWithClaims(
		accessToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return 0, errors.New("invalid signing method")
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		},
	)

	if err != nil {
		return 0, errors.New("invalid token")
	}

	if !token.Valid {
		return 0, errors.New("invalid token")
	}

	if claims.TokenType != "access_token" {
		return 0, errors.New("invalid token type")
	}

	userID, err := strconv.ParseUint(
		claims.Subject,
		10,
		64,
	)

	if err != nil {
		return 0, errors.New("invalid id")
	}

	return userID, nil

}
