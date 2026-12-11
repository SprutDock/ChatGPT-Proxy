package platform

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"sprutdock/cert-agent/internal/state"
)

var errProxyNotListening = errors.New("local proxy tunnel is not listening")

func VerifyProxyOwner(state.Paths) error {
	address := netip.MustParseAddrPort(ProxyAddress)
	inode, err := proxyListenerInode(address)
	if err != nil {
		return err
	}
	pid, err := systemctl("show", "--property=MainPID", "--value", stunnelService)
	if err != nil {
		return err
	}
	if value, err := strconv.Atoi(pid); err != nil || value <= 0 {
		return ErrProxyOwnerConflict
	}
	directory := filepath.Join("/proc", pid, "fd")
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return errProxyNotListening
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		target, err := os.Readlink(filepath.Join(directory, entry.Name()))
		if err == nil && target == "socket:["+inode+"]" {
			return nil
		}
	}
	return ErrProxyOwnerConflict
}

func proxyListenerInode(address netip.AddrPort) (string, error) {
	ipv4 := address.Addr().As4()
	local := fmt.Sprintf("%08X:%04X", binary.NativeEndian.Uint32(ipv4[:]), address.Port())
	wildcard := fmt.Sprintf("00000000:%04X", address.Port())
	file, err := os.Open("/proc/net/tcp")
	if err != nil {
		return "", err
	}
	defer file.Close()
	rows := bufio.NewScanner(file)
	for rows.Scan() {
		fields := strings.Fields(rows.Text())
		if len(fields) > 9 && fields[3] == "0A" && (fields[1] == local || fields[1] == wildcard) {
			return fields[9], nil
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return "", errProxyNotListening
}
