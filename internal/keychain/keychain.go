package keychain

import (
	"fmt"
	"os/exec"
	"strings"
)

const serviceName = "sshm"

// SetPassword stores a password in macOS Keychain.
func SetPassword(hostAlias, password string) error {
	// Delete existing entry first (ignore error if not found)
	_ = DeletePassword(hostAlias)

	cmd := exec.Command("security", "add-generic-password",
		"-s", serviceName,
		"-a", hostAlias,
		"-w", password,
		"-U", // update if exists
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("keychain set: %w: %s", err, string(output))
	}
	return nil
}

// GetPassword retrieves a password from macOS Keychain.
func GetPassword(hostAlias string) (string, error) {
	cmd := exec.Command("security", "find-generic-password",
		"-s", serviceName,
		"-a", hostAlias,
		"-w",
	)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("keychain get: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// DeletePassword removes a password from macOS Keychain.
func DeletePassword(hostAlias string) error {
	cmd := exec.Command("security", "delete-generic-password",
		"-s", serviceName,
		"-a", hostAlias,
	)
	_, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("keychain delete: %w", err)
	}
	return nil
}
