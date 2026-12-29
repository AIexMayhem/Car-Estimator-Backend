// Package identity defines the access-token contract shared by trusted services.
package identity

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const issuer = "car-estimator/auth"

func Key() ([]byte, error) {
	key := os.Getenv("SECRET_KEY")
	if len(strings.TrimSpace(key)) < 32 {
		return nil, errors.New("SECRET_KEY must contain at least 32 bytes")
	}
	return []byte(key), nil
}

func Issue(id uuid.UUID) (string, error) {
	key, err := Key()
	if err != nil {
		return "", err
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{Issuer: issuer, Subject: id.String(), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)), ID: uuid.NewString()}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
}

func Subject(ctx context.Context) (string, error) {
	denied := status.Error(codes.Unauthenticated, "valid access token required")
	values := metadata.ValueFromIncomingContext(ctx, "authorization")
	if len(values) != 1 {
		return "", denied
	}
	fields := strings.Fields(values[0])
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return "", denied
	}
	key, err := Key()
	if err != nil {
		return "", status.Error(codes.Internal, "authentication configuration")
	}
	claims := new(jwt.RegisteredClaims)
	token, err := jwt.ParseWithClaims(fields[1], claims, func(*jwt.Token) (any, error) { return key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer(issuer), jwt.WithIssuedAt())
	if err != nil || !token.Valid {
		return "", denied
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil || id == uuid.Nil {
		return "", denied
	}
	return id.String(), nil
}
