package platform

import (
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestProxyListenerInode(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "0.0.0.0"} {
		t.Run(host, func(t *testing.T) {
			listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.ParseIP(host)})
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			port := listener.Addr().(*net.TCPAddr).AddrPort().Port()
			address := netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), port)
			inode, err := proxyListenerInode(address)
			if err != nil {
				t.Fatal(err)
			}
			file, err := listener.File()
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			target, err := os.Readlink(filepath.Join("/proc/self/fd", strconv.FormatUint(uint64(file.Fd()), 10)))
			if err != nil {
				t.Fatal(err)
			}
			if target != "socket:["+inode+"]" {
				t.Fatalf("listener inode %s does not match descriptor %s", inode, target)
			}
		})
	}
}
