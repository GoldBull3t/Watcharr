package authmiddleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
)

func setupAuthTestRouter(cfg *config.ServerConfig) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", AuthRequired(cfg), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func signTestToken(t *testing.T, secret string, claims entity.TokenClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign test token: %v", err)
	}
	return s
}

func TestAuthRequired_ValidToken(t *testing.T) {
	cfg := &config.ServerConfig{JWT_SECRET: "test-secret-key"}
	r := setupAuthTestRouter(cfg)

	tok := signTestToken(t, cfg.JWT_SECRET, entity.TokenClaims{
		UserID:   1,
		Username: "alice",
		Type:     entity.WATCHARR_USER,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "watcharr",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", tok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestAuthRequired_RejectsExpiredWrongIssuerAndMissingIAT(t *testing.T) {
	cfg := &config.ServerConfig{JWT_SECRET: "test-secret-key"}
	r := setupAuthTestRouter(cfg)

	tests := []struct {
		name   string
		claims entity.TokenClaims
	}{
		{
			name: "expired token",
			claims: entity.TokenClaims{
				UserID: 1, Username: "alice",
				RegisteredClaims: jwt.RegisteredClaims{
					Issuer:    "watcharr",
					IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
				},
			},
		},
		{
			name: "wrong issuer",
			claims: entity.TokenClaims{
				UserID: 1, Username: "alice",
				RegisteredClaims: jwt.RegisteredClaims{
					Issuer:    "evil-issuer",
					IssuedAt:  jwt.NewNumericDate(time.Now()),
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				},
			},
		},
		{
			name: "missing iat does not panic",
			claims: entity.TokenClaims{
				UserID: 1, Username: "alice",
				RegisteredClaims: jwt.RegisteredClaims{
					Issuer:    "watcharr",
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tok := signTestToken(t, cfg.JWT_SECRET, tc.claims)
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			req.Header.Set("Authorization", tok)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401 for %s, got %d (%s)", tc.name, w.Code, w.Body.String())
			}
		})
	}
}
