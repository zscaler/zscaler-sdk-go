package zscaler

import (
	"context"

	"github.com/zscaler/zscaler-sdk-go/v3/cache"
)

// ContextWithFreshCache returns a copy of ctx whose GET requests skip the
// response cache and always reach the API. The fresh response is still cached,
// so later reads that use the cache get it. Every other request keeps using
// the cache, so use this only for reads that must see the current state, such
// as polling an object until it reaches a status:
//
//	ctx := zscaler.ContextWithFreshCache(ctx)
//	gw, err := ztgateway.Get(ctx, service, id)
//
// It applies to the OneAPI client and to the ZIA and ZTW legacy clients. It
// has no effect when caching is disabled.
func ContextWithFreshCache(ctx context.Context) context.Context {
	return cache.ContextWithFreshCache(ctx)
}
