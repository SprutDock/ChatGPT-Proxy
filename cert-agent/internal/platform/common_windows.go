package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"sprutdock/cert-agent/internal/state"
)

func Paths() (state.Paths, error) {
	executable, err := os.Executable()
	if err != nil {
		return state.Paths{}, err
	}
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return state.Paths{}, fmt.Errorf("current user home is unavailable")
		}
		localAppData = filepath.Join(home, "AppData", "Local")
	}
	stateDirectory := filepath.Join(localAppData, "SprutDock", "ChatGPT Proxy")
	return state.NewPaths(filepath.Dir(executable), stateDirectory), nil
}

func StunnelPath(path string) string {
	return filepath.ToSlash(path)
}

func StunnelStorePath(resources, path string) (string, error) {
	configDirectory := filepath.Join(resources, "config")
	relativePath, err := filepath.Rel(configDirectory, path)
	if err == nil {
		return filepath.ToSlash(relativePath), nil
	}
	if filepath.IsAbs(path) {
		return StunnelPath(path), nil
	}
	return "", fmt.Errorf("%w: stunnel store path must be absolute: %v", ErrStunnelPathUnavailable, err)
}

func StunnelForegroundOption() string {
	return ""
}

func StunnelPIDFile(p state.Paths) string {
	return filepath.Join(p.State, "stunnel.pid")
}

func SchedulerAgentPath(p state.Paths) string {
	return filepath.Join(p.State, "certificate-task.xml")
}
