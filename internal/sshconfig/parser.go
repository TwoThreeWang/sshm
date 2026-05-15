package sshconfig

import (
	"fmt"
	"os"
	"strings"

	"github.com/kevinburke/ssh_config"
)

// sanitizeHostname removes invalid characters from HostName.
// Only ASCII letters, digits, hyphens, and dots are allowed.
func sanitizeHostname(s string) string {
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '.' {
			return r
		}
		return -1
	}, s)
}

// sanitizeAlias cleans the Host alias.
// Spaces are replaced with hyphens (spaces break SSH argument parsing).
// Chinese and other Unicode characters are preserved.
func sanitizeAlias(s string) string {
	return strings.ReplaceAll(s, " ", "-")
}

// HostEntry represents a parsed SSH config host block.
type HostEntry struct {
	Alias        string
	HostName     string
	User         string
	Port         string
	IdentityFile string
	AuthMode     string // "key" or "password"
}

const configPath = "~/.ssh/config"

// expandPath expands ~ to the user's home directory.
func expandPath(path string) string {
	if strings.HasPrefix(path, "~") {
		home, _ := os.UserHomeDir()
		return home + path[1:]
	}
	return path
}

// LoadConfig reads and parses ~/.ssh/config.
func LoadConfig() ([]HostEntry, *ssh_config.Config, error) {
	f, err := os.Open(expandPath(configPath))
	if err != nil {
		return nil, nil, fmt.Errorf("open ssh config: %w", err)
	}
	defer f.Close()

	cfg, err := ssh_config.Decode(f)
	if err != nil {
		return nil, nil, fmt.Errorf("parse ssh config: %w", err)
	}

	var hosts []HostEntry
	for _, host := range cfg.Hosts {
		// Skip wildcard patterns and negation patterns
		alias := host.Patterns[0].String()
		if alias == "*" || strings.Contains(alias, "!") || strings.Contains(alias, "*") {
			continue
		}

		hostname, _ := cfg.Get(alias, "HostName")
		user, _ := cfg.Get(alias, "User")
		port, _ := cfg.Get(alias, "Port")
		identityFile, _ := cfg.Get(alias, "IdentityFile")

		// Normalize defaults
		if hostname == "" {
			hostname = alias
		}
		if user == "" {
			user = ""
		}
		if port == "" {
			port = "22"
		}

		// Expand ~ in IdentityFile
		if identityFile != "" {
			identityFile = expandPath(identityFile)
		}

		authMode := "password"
		if identityFile != "" {
			authMode = "key"
		}

		hosts = append(hosts, HostEntry{
			Alias:        alias,
			HostName:     hostname,
			User:         user,
			Port:         port,
			IdentityFile: identityFile,
			AuthMode:     authMode,
		})
	}

	return hosts, cfg, nil
}

// AddHost appends a new Host block to ~/.ssh/config.
func AddHost(entry HostEntry) error {
	entry.Alias = sanitizeAlias(entry.Alias)
	entry.HostName = sanitizeHostname(entry.HostName)
	path := expandPath(configPath)
	content, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read ssh config: %w", err)
	}

	var lines []string
	if len(content) > 0 {
		lines = strings.Split(string(content), "\n")
		// Remove trailing empty line if present
		if len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
	}

	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("Host %s", entry.Alias))
	if entry.HostName != "" {
		lines = append(lines, fmt.Sprintf("  HostName %s", entry.HostName))
	}
	if entry.User != "" {
		lines = append(lines, fmt.Sprintf("  User %s", entry.User))
	}
	if entry.Port != "" && entry.Port != "22" {
		lines = append(lines, fmt.Sprintf("  Port %s", entry.Port))
	}
	if entry.IdentityFile != "" {
		// Store with ~ prefix for portability
		home, _ := os.UserHomeDir()
		displayPath := strings.Replace(entry.IdentityFile, home, "~", 1)
		lines = append(lines, fmt.Sprintf("  IdentityFile %s", displayPath))
	}
	lines = append(lines, "")

	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0600)
}

// UpdateHost modifies an existing Host block in ~/.ssh/config.
func UpdateHost(oldAlias string, entry HostEntry) error {
	// Simple approach: remove old, add new
	if err := RemoveHost(oldAlias); err != nil {
		return err
	}
	return AddHost(entry)
}

// RemoveHost deletes a Host block from ~/.ssh/config using line-based parsing.
func RemoveHost(alias string) error {
	path := expandPath(configPath)
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read ssh config: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	var result []string
	inTarget := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Detect "Host <alias>" line
		if strings.HasPrefix(trimmed, "Host ") {
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 && parts[1] == alias {
				inTarget = true
				continue
			}
			// New Host block starts, stop skipping
			inTarget = false
		}

		// Detect start of next block (non-indented, non-empty, non-comment line)
		if inTarget && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && trimmed != "" && !strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "Host ") {
			inTarget = false
		}

		if !inTarget {
			result = append(result, line)
		}
	}

	// Clean up multiple consecutive blank lines
	var cleaned []string
	prevBlank := false
	for _, line := range result {
		isBlank := strings.TrimSpace(line) == ""
		if isBlank && prevBlank {
			continue
		}
		cleaned = append(cleaned, line)
		prevBlank = isBlank
	}

	return os.WriteFile(path, []byte(strings.Join(cleaned, "\n")), 0600)
}

// GetAuthMode returns the auth mode for a host alias by checking its IdentityFile.
func GetAuthMode(alias string) string {
	cfgPath := expandPath(configPath)
	f, err := os.Open(cfgPath)
	if err != nil {
		return "password"
	}
	defer f.Close()

	cfg, err := ssh_config.Decode(f)
	if err != nil {
		return "password"
	}

	identityFile, _ := cfg.Get(alias, "IdentityFile")
	if identityFile != "" {
		return "key"
	}
	return "password"
}
