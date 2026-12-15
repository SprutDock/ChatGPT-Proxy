package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"sprutdock/cert-agent/internal/state"
)

const (
	StunnelLabel = "com.sprutdock.proxy.stunnel"
	AgentLabel   = "com.sprutdock.cert-agent.scheduled"
)

func Paths() (state.Paths, error) {
	executable, err := os.Executable()
	if err != nil {
		return state.Paths{}, err
	}
	resources := filepath.Dir(executable)
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return state.Paths{}, fmt.Errorf("current user home is unavailable")
	}
	home, err = filepath.Abs(home)
	if err != nil {
		return state.Paths{}, fmt.Errorf("current user home is unavailable")
	}
	stateDirectory := filepath.Join(home, "Library", "Application Support", "SprutDock Proxy")
	return state.NewPaths(resources, stateDirectory), nil
}

func CurrentUID() (string, error) {
	uid := os.Getuid()
	if uid < 0 {
		return "", fmt.Errorf("current user id is unavailable")
	}
	return strconv.Itoa(uid), nil
}

func StunnelAgentPath(p state.Paths) string {
	return filepath.Join(homeDirectory(p), "Library", "LaunchAgents", StunnelLabel+".plist")
}

func SchedulerAgentPath(p state.Paths) string {
	return filepath.Join(homeDirectory(p), "Library", "LaunchAgents", AgentLabel+".plist")
}

func homeDirectory(p state.Paths) string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		if absolute, absErr := filepath.Abs(home); absErr == nil {
			return absolute
		}
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(p.State)))
}
