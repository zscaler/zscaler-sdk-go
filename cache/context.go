package cache

import "context"

type freshCacheContextKey struct{}

// ContextWithFreshCache marks ctx so that GET requests made with it skip the
// cache lookup and always reach the API. The fresh response is still cached,
// so later reads that use the cache get it. Requests made with any other
// context use the cache as usual.
func ContextWithFreshCache(ctx context.Context) context.Context {
	return context.WithValue(ctx, freshCacheContextKey{}, true)
}

// FreshCacheFromContext reports whether ctx was marked with
// ContextWithFreshCache.
func FreshCacheFromContext(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	fresh, _ := ctx.Value(freshCacheContextKey{}).(bool)
	return fresh
}
