package middleware

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type contextKey string

const (
	CognitoSubKey contextKey = "cognito_sub"
	EmailKey      contextKey = "email"
	NameKey       contextKey = "name"
)

// Service Token secret - must match BFF secret
var serviceTokenSecret = []byte(getEnvOrDefault("SERVICE_TOKEN_SECRET", "service-token-secret-key-for-development"))

// Service Token Issuer/Audience
const (
	expectedIssuer   = "sorosoro-bff"
	expectedAudience = "sorosoro-api"
)

// Claims represents Service Token claims
type Claims struct {
	Sub        string `json:"sub"` // Application user ID (Cognito sub)
	Email      string `json:"email"`
	Name       string `json:"name"`
	CognitoSub string `json:"cognito_sub"` // Reference only
	jwt.RegisteredClaims
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// AuthUnaryInterceptor creates a gRPC unary interceptor for Mock JWT authentication
func AuthUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Skip authentication for health check
		if strings.HasPrefix(info.FullMethod, "/grpc.health") {
			return handler(ctx, req)
		}

		// 1. Get JWT from metadata
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		authHeader := md.Get("authorization")
		if len(authHeader) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}

		// 2. Remove "Bearer " prefix
		tokenString := strings.TrimPrefix(authHeader[0], "Bearer ")

		// 3. Parse and validate Service Token
		token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			// Verify signing method (HS256)
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return serviceTokenSecret, nil
		})

		if err != nil || !token.Valid {
			return nil, status.Error(codes.Unauthenticated, fmt.Sprintf("invalid service token: %v", err))
		}

		claims, ok := token.Claims.(*Claims)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "invalid claims")
		}

		// 4. Verify Issuer and Audience (重要：Cognito依存を排除)
		if claims.Issuer != expectedIssuer {
			return nil, status.Error(codes.Unauthenticated, fmt.Sprintf("invalid issuer: expected %s, got %s", expectedIssuer, claims.Issuer))
		}

		validAudience := false
		for _, aud := range claims.Audience {
			if aud == expectedAudience {
				validAudience = true
				break
			}
		}
		if !validAudience {
			return nil, status.Error(codes.Unauthenticated, fmt.Sprintf("invalid audience: expected %s", expectedAudience))
		}

		// 5. Set user info in context
		ctx = context.WithValue(ctx, CognitoSubKey, claims.Sub)
		ctx = context.WithValue(ctx, EmailKey, claims.Email)
		ctx = context.WithValue(ctx, NameKey, claims.Name)

		// 6. Call next handler
		return handler(ctx, req)
	}
}

// GetCognitoSubFromContext extracts cognito_sub from context
func GetCognitoSubFromContext(ctx context.Context) (string, error) {
	sub, ok := ctx.Value(CognitoSubKey).(string)
	if !ok || sub == "" {
		return "", status.Error(codes.Internal, "cognito_sub not found in context")
	}
	return sub, nil
}

// GetEmailFromContext extracts email from context
func GetEmailFromContext(ctx context.Context) string {
	email, _ := ctx.Value(EmailKey).(string)
	return email
}

// GetNameFromContext extracts name from context
func GetNameFromContext(ctx context.Context) string {
	name, _ := ctx.Value(NameKey).(string)
	return name
}
