package platform

import (
	"net/netip"
	"os"
	"os/exec"
)

const ProxyAddress = "127.0.0.1:3128"

func proxyPort() uint16 {
	return netip.MustParseAddrPort(ProxyAddress).Port()
}

func Command(name string, args ...string) *exec.Cmd {
	return exec.Command(name, args...)
}

func available(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
