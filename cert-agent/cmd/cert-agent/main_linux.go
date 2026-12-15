package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"sprutdock/cert-agent/internal/agent"
	"sprutdock/cert-agent/internal/platform"
	"sprutdock/cert-agent/internal/state"
	"sprutdock/cert-agent/internal/tunnel"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "--help" || os.Args[1] == "-h" {
		fmt.Println("Usage: chatgpt-proxy {start|chatgpt|codex|status|stop|configure-codex}")
		return
	}
	if err := checkInvocation(os.Geteuid(), os.Getenv("SUDO_USER")); err != nil {
		fail(err.Error())
	}
	command := os.Args[1]
	switch command {
	case "start", "chatgpt", "codex", "status", "stop":
		if err := runLinux(command, os.Args[2:]); err != nil {
			fail(err.Error())
		}
	default:
		runAgent()
	}
}

func checkInvocation(euid int, sudoUser string) error {
	if euid == 0 && sudoUser != "" {
		return errors.New("run ChatGPT Proxy from your regular user account without sudo")
	}
	return nil
}

func chatgptArguments(euid int, extra []string) []string {
	arguments := []string{"--proxy-server=" + tunnel.ProxyURL}
	if euid == 0 {
		// Chromium refuses to start as root unless its sandbox is disabled.
		arguments = append(arguments, "--no-sandbox")
	}
	return append(arguments, extra...)
}

func runLinux(command string, arguments []string) error {
	var client *exec.Cmd
	switch command {
	case "chatgpt":
		client = exec.Command("chatgpt", chatgptArguments(os.Geteuid(), arguments)...)
	case "codex":
		client = exec.Command("codex", arguments...)
	default:
		if len(arguments) != 0 {
			return fmt.Errorf("%s does not accept options", command)
		}
	}
	if client != nil && client.Err != nil {
		return fmt.Errorf("could not find %s in PATH: %w", command, client.Err)
	}
	p, err := platform.Paths()
	if err != nil {
		return err
	}
	if command == "status" {
		runAgent()
		if err := platform.VerifyProxyOwner(p); err != nil {
			return err
		}
		fmt.Println("Proxy listening at", tunnel.ProxyURL)
		return nil
	}
	if err := updateProxy(p, command); err != nil || command == "stop" {
		return err
	}
	if client == nil {
		fmt.Println("Proxy ready at", tunnel.ProxyURL)
		return nil
	}
	noProxy := strings.Trim(os.Getenv("NO_PROXY")+","+os.Getenv("no_proxy"), ",")
	if noProxy != "" {
		noProxy += ","
	}
	noProxy += tunnel.NoProxyHosts
	client.Env = append(os.Environ(),
		"HTTP_PROXY="+tunnel.ProxyURL, "http_proxy="+tunnel.ProxyURL,
		"HTTPS_PROXY="+tunnel.ProxyURL, "https_proxy="+tunnel.ProxyURL,
		"NO_PROXY="+noProxy, "no_proxy="+noProxy)
	return syscall.Exec(client.Path, client.Args, client.Environ())
}

func updateProxy(p state.Paths, command string) error {
	if err := state.EnsurePrivateDir(p.State); err != nil {
		return err
	}
	unlock, err := state.LockFile(filepath.Join(p.State, "launcher.lock"))
	if err != nil {
		return err
	}
	defer unlock()
	if command == "stop" {
		return platform.StopProxy()
	}
	fmt.Fprintln(os.Stderr, "Checking the SprutDock proxy…")
	if err := agent.EnsureWithEvents(p, true, agent.NewInvitationPrompt(terminalInvitation)); err != nil {
		return err
	}
	return platform.StartBackgroundCheck()
}

func terminalInvitation() (string, error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return "", errors.New("open a terminal to enter your SprutDock invitation")
	}
	defer tty.Close()
	prompt := exec.Command("bash", "-c", `IFS= read -rs -n 257 -p 'Введите код-приглашение с почты: ' invitation && printf '%s\n' "$invitation"`)
	prompt.Env = append(os.Environ(), "BASH_ENV=")
	prompt.Stdin, prompt.Stderr = tty, tty
	value, err := prompt.Output()
	fmt.Fprintln(tty)
	if err != nil {
		return "", errors.New("could not read the SprutDock invitation")
	}
	return string(value), nil
}
