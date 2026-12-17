package tunnel

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"sprutdock/cert-agent/internal/state"
)

type timeoutError struct{}

func (timeoutError) Error() string   { return "read tcp 127.0.0.1:1->127.0.0.1:3128: i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

func TestDescribeProbeError(t *testing.T) {
	explained := describeProbeError(timeoutError{})
	if !strings.Contains(explained.Error(), "check DNS and network access to sprutdock.com") {
		t.Fatalf("timeout was not explained: %v", explained)
	}
	if !errors.Is(explained, timeoutError{}) {
		t.Fatalf("timeout cause was lost: %v", explained)
	}

	plain := errors.New("connection refused")
	if got := describeProbeError(plain); got != plain {
		t.Fatalf("non-timeout error was rewritten: %v", got)
	}
	if err := describeProbeError(nil); err != nil {
		t.Fatalf("nil error was not preserved: %v", err)
	}
}

func writeTestStunnelConfig(t *testing.T, paths state.Paths, lookup proxyLookup, now func() time.Time) (string, bool) {
	t.Helper()
	changed, err := writeStunnelConfig(paths, lookup, now)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected a new or updated stunnel configuration")
	}
	data, err := os.ReadFile(paths.StunnelConf)
	if err != nil {
		t.Fatal(err)
	}
	return string(data), changed
}

func TestWriteStunnelConfigUsesFreshCachedProxyAddress(t *testing.T) {
	paths := state.NewPaths(t.TempDir(), t.TempDir())
	now := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)
	lookups := 0
	lookup := func(context.Context) ([]net.IP, error) {
		lookups++
		return []net.IP{net.ParseIP("192.0.2.10")}, nil
	}

	config, _ := writeTestStunnelConfig(t, paths, lookup, func() time.Time { return now })
	for _, line := range []string{
		"connect = 192.0.2.10:3128",
		"sni = sprutdock.com",
		"checkHost = sprutdock.com",
		"verifyChain = yes",
	} {
		if !strings.Contains(config, line+"\n") {
			t.Fatalf("configuration is missing %q:\n%s", line, config)
		}
	}
	info, err := os.Stat(paths.ProxyCacheFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("proxy cache permissions = %o, want 600", info.Mode().Perm())
	}

	changed, err := writeStunnelConfig(paths, func(context.Context) ([]net.IP, error) {
		lookups++
		return nil, errors.New("DNS must not be called while the cache is fresh")
	}, func() time.Time { return now.Add(9 * time.Minute) })
	if err != nil {
		t.Fatal(err)
	}
	if changed || lookups != 1 {
		t.Fatalf("fresh cache: changed=%v, lookups=%d, want false and 1", changed, lookups)
	}
}

func TestWriteStunnelConfigKeepsCachedProxyAddressWhenDNSFails(t *testing.T) {
	paths := state.NewPaths(t.TempDir(), t.TempDir())
	now := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)
	writeTestStunnelConfig(t, paths, func(context.Context) ([]net.IP, error) {
		return []net.IP{net.ParseIP("192.0.2.10")}, nil
	}, func() time.Time { return now })

	lookups := 0
	changed, err := writeStunnelConfig(paths, func(context.Context) ([]net.IP, error) {
		lookups++
		return nil, errors.New("EAI_NONAME")
	}, func() time.Time { return now.Add(proxyCacheTTL + time.Minute) })
	if err != nil {
		t.Fatal(err)
	}
	if changed || lookups != 1 {
		t.Fatalf("DNS failure with cached address: changed=%v, lookups=%d, want false and 1", changed, lookups)
	}
	config, err := os.ReadFile(paths.StunnelConf)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(config), "connect = 192.0.2.10:3128\n") {
		t.Fatalf("cached address was not preserved:\n%s", config)
	}
}

func TestWriteStunnelConfigRefreshesStaleProxyAddress(t *testing.T) {
	paths := state.NewPaths(t.TempDir(), t.TempDir())
	now := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)
	writeTestStunnelConfig(t, paths, func(context.Context) ([]net.IP, error) {
		return []net.IP{net.ParseIP("192.0.2.10")}, nil
	}, func() time.Time { return now })

	config, _ := writeTestStunnelConfig(t, paths, func(context.Context) ([]net.IP, error) {
		return []net.IP{net.ParseIP("2001:db8::1"), net.ParseIP("198.51.100.20")}, nil
	}, func() time.Time { return now.Add(proxyCacheTTL + time.Minute) })
	if !strings.Contains(config, "connect = 198.51.100.20:3128\n") {
		t.Fatalf("stale address was not refreshed with an IPv4 address:\n%s", config)
	}
	cache, ok := loadProxyAddressCache(paths.ProxyCacheFile)
	if !ok || cache.Address != "198.51.100.20" || !cache.UpdatedAt.Equal(now.Add(proxyCacheTTL+time.Minute)) {
		t.Fatalf("unexpected proxy cache: %+v, ok=%v", cache, ok)
	}
}

func TestWriteStunnelConfigWithoutCacheKeepsHostnameFallback(t *testing.T) {
	paths := state.NewPaths(t.TempDir(), t.TempDir())
	now := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)
	config, _ := writeTestStunnelConfig(t, paths, func(context.Context) ([]net.IP, error) {
		return nil, errors.New("EAI_NONAME")
	}, func() time.Time { return now })
	if !strings.Contains(config, "connect = sprutdock.com:3128\n") {
		t.Fatalf("missing cache should keep the hostname fallback:\n%s", config)
	}
	if _, err := os.Stat(paths.ProxyCacheFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed lookup created a cache file: %v", err)
	}
}
