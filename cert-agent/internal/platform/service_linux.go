package platform

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"sprutdock/cert-agent/internal/state"
)

const (
	stunnelService = "sprutdock-proxy.service"
	agentService   = "sprutdock-cert-agent.service"
	agentTimer     = "sprutdock-cert-agent.timer"
)

func InstallBackgroundCheck(p state.Paths, interactive bool) error {
	if !interactive {
		return nil
	}
	stunnel, err := exec.LookPath("stunnel")
	if err != nil {
		stunnel, err = exec.LookPath("stunnel4")
		if err != nil {
			return errors.New("install stunnel or stunnel4 to use ChatGPT Proxy")
		}
	}
	directory, err := userUnitDirectory()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	units := map[string]string{
		stunnelService: "[Unit]\nDescription=SprutDock proxy tunnel\n\n" +
			"[Service]\nType=exec\nUMask=0077\nRestart=on-failure\nRestartSec=2s\n" +
			"ExecStart=" + unitArgument(":"+stunnel) + " " + unitArgument(p.StunnelConf) + "\n",
		agentService: "[Unit]\nDescription=Check the SprutDock proxy certificate\n\n" +
			"[Service]\nType=oneshot\nUMask=0077\nTimeoutStartSec=2min\n" +
			"Environment=" + unitArgument("XDG_STATE_HOME="+filepath.Dir(p.State)) + "\n" +
			"ExecStart=" + unitArgument(":"+executable) + " ensure --background\n",
		agentTimer: "[Unit]\nDescription=Schedule SprutDock proxy certificate checks\n\n" +
			"[Timer]\nOnActiveSec=1min\nOnUnitActiveSec=12h\n\n" +
			"[Install]\nWantedBy=timers.target\n",
	}
	for name, unit := range units {
		path := filepath.Join(directory, name)
		current, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if string(current) != unit {
			if err := state.ReplaceAtomic(path, []byte(unit), 0o600); err != nil {
				return err
			}
		}
	}
	_, err = systemctl("daemon-reload")
	return err
}

func StartBackgroundCheck() error {
	_, err := systemctl("enable", "--now", agentTimer)
	return err
}

func EnsureStunnelRunning(state.Paths) error {
	_, err := systemctl("start", stunnelService)
	return err
}

func RestartStunnel(p state.Paths) error {
	if !available(filepath.Join(p.ActiveLink, "client.pem")) {
		return StopStunnel(p)
	}
	_, err := systemctl("restart", stunnelService)
	return err
}

func StopStunnel(state.Paths) error {
	_, err := systemctl("stop", stunnelService)
	return err
}

func StopProxy() error {
	directory, err := userUnitDirectory()
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(directory, agentTimer)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if _, err := systemctl("disable", "--now", agentTimer); err != nil {
		return err
	}
	_, err = systemctl("stop", agentService, stunnelService)
	return err
}

func userUnitDirectory() (string, error) {
	directory, err := os.UserConfigDir()
	if os.Geteuid() == 0 {
		home, homeErr := homeDirectory()
		if homeErr != nil {
			return "", homeErr
		}
		directory, err = filepath.Join(home, ".config"), nil
	}
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(directory) {
		return "", errors.New("XDG_CONFIG_HOME must be an absolute path")
	}
	return filepath.Join(directory, "systemd", "user"), nil
}

func unitArgument(value string) string {
	return strconv.Quote(strings.ReplaceAll(value, "%", "%%"))
}

func systemctl(arguments ...string) (string, error) {
	output, err := Command("systemctl", append([]string{"--user"}, arguments...)...).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail == "" {
			detail = err.Error()
		}
		return "", fmt.Errorf("systemctl --user %s: %s", strings.Join(arguments, " "), detail)
	}
	return strings.TrimSpace(string(output)), nil
}
