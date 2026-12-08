package cache

import (
	"context"
	"testing"
)

func TestFreshCacheFromContext(t *testing.T) {
	if FreshCacheFromContext(context.Background()) {
		t.Fatal("an unmarked context must not skip the cache")
	}
	//nolint:staticcheck // a nil context must not panic
	if FreshCacheFromContext(nil) {
		t.Fatal("a nil context must not skip the cache")
	}
	if !FreshCacheFromContext(ContextWithFreshCache(context.Background())) {
		t.Fatal("a marked context must skip the cache")
	}
	type otherKey struct{}
	ctx := context.WithValue(ContextWithFreshCache(context.Background()), otherKey{}, "x")
	if !FreshCacheFromContext(ctx) {
		t.Fatal("the mark must survive derived contexts")
	}
}
