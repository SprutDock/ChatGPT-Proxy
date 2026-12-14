package platform

import (
	"os"
	"os/user"
	"path/filepath"

	"sprutdock/cert-agent/internal/state"
)

func homeDirectory() (string, error) {
	if os.Geteuid() == 0 {
		account, err := user.LookupId("0")
		if err != nil {
			return "", err
		}
		return account.HomeDir, nil
	}
	return os.UserHomeDir()
}

func Paths() (state.Paths, error) {
	executable, err := os.Executable()
	if err != nil {
		return state.Paths{}, err
	}
	directory := os.Getenv("XDG_STATE_HOME")
	if os.Geteuid() == 0 || !filepath.IsAbs(directory) {
		home, err := homeDirectory()
		if err != nil {
			return state.Paths{}, err
		}
		directory = filepath.Join(home, ".local", "state")
	}
	return state.NewPaths(filepath.Dir(executable), filepath.Join(directory, "sprutdock-proxy")), nil
}
