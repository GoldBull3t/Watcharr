package auth

import (
	"sync"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/internal/testutil"
)

func TestSignJWT_SetsIssuerAndExpiry(t *testing.T) {
	cfg := &config.ServerConfig{JWT_SECRET: "unit-test-secret"}
	s := &Service{cfg: cfg}

	tokStr, err := s.signJWT(42, "tester", entity.WATCHARR_USER)
	if err != nil {
		t.Fatalf("signJWT failed: %v", err)
	}

	tok, err := jwt.ParseWithClaims(tokStr, &entity.TokenClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(cfg.JWT_SECRET), nil
	}, jwt.WithIssuer("watcharr"))
	if err != nil || !tok.Valid {
		t.Fatalf("expected valid token with watcharr issuer, got err=%v", err)
	}
	claims := tok.Claims.(*entity.TokenClaims)
	if claims.ExpiresAt == nil {
		t.Fatal("expected ExpiresAt claim to be set")
	}
	if claims.IssuedAt == nil {
		t.Fatal("expected IssuedAt claim to be set")
	}
}

func TestRegisterFirstUser_ConcurrentCreatesOnlyOneAdmin(t *testing.T) {
	testutil.SetupLogging()
	db := testutil.SetupDB(t)
	cfg := &config.ServerConfig{JWT_SECRET: "unit-test-secret", SIGNUP_ENABLED: true}
	s := NewService(db, cfg, nil)

	const goroutines = 5
	var wg sync.WaitGroup
	errs := make([]error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = s.RegisterFirstUser(&UserRegisterRequest{
				Username: "admin",
				Password: "strongpassword123",
			})
		}(i)
	}
	wg.Wait()

	successes := 0
	for _, err := range errs {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected exactly 1 first-user admin registration to succeed, got %d", successes)
	}

	var count int64
	db.Model(&entity.User{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected exactly 1 user in DB, got %d", count)
	}
}
