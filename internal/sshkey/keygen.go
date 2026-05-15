package sshkey

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// KeyGenResult holds the result of key generation.
type KeyGenResult struct {
	PrivateKeyPath string
	PublicKeyPath  string
	Deployed       bool
}

func sshDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ssh")
}

// GenerateKey creates a new SSH key pair.
// keyType: "ed25519" or "rsa"
// name: filename (without path, placed in ~/.ssh/)
// passphrase: empty string for no passphrase
func GenerateKey(keyType, name, passphrase string) (*KeyGenResult, error) {
	dir := sshDir()
	privatePath := filepath.Join(dir, name)
	publicPath := privatePath + ".pub"

	// Check if key already exists
	if _, err := os.Stat(privatePath); err == nil {
		return nil, fmt.Errorf("key already exists: %s", privatePath)
	}

	args := []string{"-t", keyType, "-f", privatePath}
	if passphrase == "" {
		args = append(args, "-N", "")
	} else {
		args = append(args, "-N", passphrase)
	}
	args = append(args, "-C", name+"@sshm")

	cmd := exec.Command("ssh-keygen", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ssh-keygen failed: %w", err)
	}

	return &KeyGenResult{
		PrivateKeyPath: privatePath,
		PublicKeyPath:  publicPath,
		Deployed:       false,
	}, nil
}

// DeployKey copies the public key to a remote host using ssh-copy-id.
// This is interactive (prompts for password) and must run in a terminal.
func DeployKey(pubKeyPath, user, host, port string) error {
	target := host
	if user != "" {
		target = user + "@" + host
	}

	args := []string{"-i", pubKeyPath}
	if port != "" && port != "22" {
		args = append(args, "-p", port)
	}
	args = append(args, target)

	cmd := exec.Command("ssh-copy-id", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh-copy-id failed: %w", err)
	}
	return nil
}

// DeployCommand returns the manual ssh-copy-id command string for display.
func DeployCommand(pubKeyPath, user, host, port string) string {
	target := host
	if user != "" {
		target = user + "@" + host
	}

	var parts []string
	parts = append(parts, "ssh-copy-id", "-i", pubKeyPath)
	if port != "" && port != "22" {
		parts = append(parts, "-p", port)
	}
	parts = append(parts, target)
	return strings.Join(parts, " ")
}
