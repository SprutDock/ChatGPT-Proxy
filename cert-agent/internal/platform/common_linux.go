package platform

import (
	"os"
	"path/filepath"

	"sprutdock/cert-agent/internal/state"
)

func Paths() (state.Paths, error) {
	executable, err := os.Executable()
	if err != nil {
		return state.Paths{}, err
	}
	directory := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(directory) {
		home, err := os.UserHomeDir()
		if err != nil {
			return state.Paths{}, err
		}
		directory = filepath.Join(home, ".local", "state")
	}
	return state.NewPaths(filepath.Dir(executable), filepath.Join(directory, "sprutdock-proxy")), nil
}
