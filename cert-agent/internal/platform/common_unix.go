//go:build darwin || linux

package platform

import "sprutdock/cert-agent/internal/state"

func StunnelPath(path string) string {
	return path
}

func StunnelDirectories(p state.Paths) (string, string, error) {
	return p.Resources, p.State, nil
}

func StunnelStorePath(_, path string) (string, error) {
	return path, nil
}

func StunnelForegroundOption() string {
	return "foreground = yes"
}
