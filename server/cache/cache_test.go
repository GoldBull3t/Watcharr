package cache

import (
	"testing"
	"time"

	gocache "github.com/robfig/go-cache"
)

func TestCreateCacheKey_MapOrderIndependent(t *testing.T) {
	m1 := map[string]string{"a": "1", "b": "2", "c": "3"}
	m2 := map[string]string{"c": "3", "a": "1", "b": "2"}
	k1 := CreateCacheKey("test", m1)
	k2 := CreateCacheKey("test", m2)
	if k1 != k2 {
		t.Fatalf("expected identical keys regardless of map order, got %q vs %q", k1, k2)
	}
}

func TestGetCache_HandlesNilAndTypeMismatch(t *testing.T) {
	c := gocache.New(time.Minute, time.Minute)
	c.Set("nilval", nil, 0)
	c.Set("strval", "hello", 0)

	var outInt int
	if GetCache(c, "nilval", &outInt) {
		t.Fatal("expected false for nil cached value")
	}
	if GetCache(c, "strval", &outInt) {
		t.Fatal("expected false for type mismatch")
	}

	var outStr string
	if !GetCache(c, "strval", &outStr) || outStr != "hello" {
		t.Fatalf("expected true and 'hello', got %q", outStr)
	}
}
