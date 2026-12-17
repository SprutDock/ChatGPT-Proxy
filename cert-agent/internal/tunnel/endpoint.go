package tunnel

import (
	"context"
	"encoding/json"
	"net"
	"net/netip"
	"os"
	"time"

	"sprutdock/cert-agent/internal/state"
)

const (
	proxyCacheTTL      = 10 * time.Minute
	proxyLookupTimeout = 3 * time.Second
)

type proxyLookup func(context.Context) ([]net.IP, error)

type proxyAddressCache struct {
	Address   string    `json:"address"`
	UpdatedAt time.Time `json:"updated_at"`
}

func lookupProxyAddresses(ctx context.Context) ([]net.IP, error) {
	return net.DefaultResolver.LookupIP(ctx, "ip4", proxyHost)
}

func proxyEndpoint(p state.Paths, lookup proxyLookup, now func() time.Time) string {
	cached, hasCache := loadProxyAddressCache(p.ProxyCacheFile)
	if hasCache {
		age := now().Sub(cached.UpdatedAt)
		if age >= 0 && age < proxyCacheTTL {
			return cached.Address
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), proxyLookupTimeout)
	defer cancel()
	addresses, err := lookup(ctx)
	if err == nil {
		for _, address := range addresses {
			if ipv4 := address.To4(); ipv4 != nil {
				value := ipv4.String()
				_ = saveProxyAddressCache(p.ProxyCacheFile, proxyAddressCache{Address: value, UpdatedAt: now().UTC()})
				return value
			}
		}
	}
	if hasCache {
		return cached.Address
	}
	return proxyHost
}

func loadProxyAddressCache(path string) (proxyAddressCache, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return proxyAddressCache{}, false
	}
	var cache proxyAddressCache
	if json.Unmarshal(data, &cache) != nil || cache.UpdatedAt.IsZero() {
		return proxyAddressCache{}, false
	}
	address, err := netip.ParseAddr(cache.Address)
	if err != nil || !address.Is4() || address.String() != cache.Address {
		return proxyAddressCache{}, false
	}
	return cache, true
}

func saveProxyAddressCache(path string, cache proxyAddressCache) error {
	data, err := json.Marshal(cache)
	if err != nil {
		return err
	}
	return state.WriteAtomic(path, data, 0o600)
}
