package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const claimsContextKey contextKey = "jwtClaims"

type Claims struct {
	UserID uint
	Email  string
	Nama   string
}

func JWTAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "token tidak ditemukan"})
				return
			}

			parts := strings.Fields(authHeader)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "format token tidak valid"})
				return
			}

			tokenString := parts[1]
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("metode tanda tangan tidak valid")
				}
				return []byte(secret), nil
			})
			if err != nil || !token.Valid {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "token tidak valid"})
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "token tidak valid"})
				return
			}

			userID := parseUserID(claims["sub"])
			if userID == 0 {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "token tidak valid"})
				return
			}

			ctx := context.WithValue(r.Context(), claimsContextKey, Claims{
				UserID: userID,
				Email:  stringValue(claims["email"]),
				Nama:   stringValue(claims["nama"]),
			})

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func ClaimsFromContext(ctx context.Context) (Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(Claims)
	return claims, ok
}

func parseUserID(value any) uint {
	switch typed := value.(type) {
	case float64:
		return uint(typed)
	case int:
		if typed < 0 {
			return 0
		}
		return uint(typed)
	case int64:
		if typed < 0 {
			return 0
		}
		return uint(typed)
	case uint:
		return typed
	case uint64:
		return uint(typed)
	default:
		return 0
	}
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}
