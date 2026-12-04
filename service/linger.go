package service

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"

	"github.com/flanksource/commons/logger"
)

func lingerError(username string) error {
	return fmt.Errorf("linger is off for %s, so systemd stops its user services at logout; run: sudo loginctl enable-linger %s (or pass --enable-linger)", username, username)
}

func parseLinger(out string) (bool, error) {
	switch strings.TrimSpace(out) {
	case "Linger=yes":
		return true, nil
	case "Linger=no":
		return false, nil
	}
	return false, fmt.Errorf("unexpected loginctl output %q (want Linger=yes|no)", out)
}

// ensureLinger fails while linger is off for the current user, unless enable
// is set, in which case it runs `sudo loginctl enable-linger <user>`.
func ensureLinger(enable bool) error {
	current, err := user.Current()
	if err != nil {
		return fmt.Errorf("resolve current user: %w", err)
	}
	on, err := lingerEnabled(current.Username)
	if err != nil || on {
		return err
	}
	if !enable {
		return lingerError(current.Username)
	}
	cmd := exec.Command("sudo", "loginctl", "enable-linger", current.Username)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stderr, os.Stderr
	logger.Infof("Enabling linger: sudo loginctl enable-linger %s", current.Username)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("sudo loginctl enable-linger %s: %w", current.Username, err)
	}
	return nil
}

func lingerEnabled(username string) (bool, error) {
	out, err := exec.Command("loginctl", "show-user", username, "-p", "Linger").CombinedOutput()
	if err != nil {
		return false, fmt.Errorf("loginctl show-user %s -p Linger: %w: %s", username, err, strings.TrimSpace(string(out)))
	}
	return parseLinger(string(out))
}
