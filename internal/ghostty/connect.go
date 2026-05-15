package ghostty

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"sshm/internal/keychain"
)

// detectTerminal returns the current terminal emulator name from TERM_PROGRAM.
func detectTerminal() string {
	return strings.ToLower(os.Getenv("TERM_PROGRAM"))
}

// preparePassword copies password to clipboard and shows hint. Returns skip=false if no password needed.
func preparePassword(hostAlias, authMode string) error {
	if authMode != "password" {
		return nil
	}
	password, err := keychain.GetPassword(hostAlias)
	if err != nil {
		return fmt.Errorf("get password from keychain: %w", err)
	}
	if err := CopyToClipboard(password); err != nil {
		return fmt.Errorf("copy to clipboard: %w", err)
	}
	ClearClipboardAfter(30 * time.Second)
	fmt.Fprintf(os.Stderr, "\n  ✓ Password copied to clipboard, paste when SSH prompts. Clipboard clears in 30s.\n")
	return nil
}

// sshArgs returns the command args for running SSH with TERM set.
func sshArgs(hostAlias string) []string {
	return []string{"env", "TERM=xterm-256color", "ssh", hostAlias}
}

// openInTerminal opens a new terminal window/tab running `ssh <hostAlias>`.
// Detects the current terminal emulator and uses its native method.
func openInTerminal(hostAlias string) error {
	term := detectTerminal()
	args := sshArgs(hostAlias)

	switch term {
	case "ghostty":
		return exec.Command("ghostty", append([]string{"-e"}, args...)...).Start()

	case "tabby":
		return exec.Command("open", append([]string{"-a", "Tabby", "--args"}, args...)...).Start()

	case "iterm.app":
		cmd := fmt.Sprintf("env TERM=xterm-256color ssh %s", hostAlias)
		script := fmt.Sprintf(`tell application "iTerm2" to create window with default profile command "%s"`, cmd)
		return exec.Command("osascript", "-e", script).Start()

	case "apple_terminal":
		cmd := fmt.Sprintf("env TERM=xterm-256color ssh %s", hostAlias)
		script := fmt.Sprintf(`tell application "Terminal" to do script "%s"`, cmd)
		return exec.Command("osascript", "-e", script).Start()

	case "wezterm":
		return exec.Command("wezterm", append([]string{"cli", "spawn", "--"}, args...)...).Start()

	case "kitty":
		return exec.Command("kitty", append([]string{"--hold"}, args...)...).Start()

	case "alacritty":
		return exec.Command("alacritty", append([]string{"-e"}, args...)...).Start()

	default:
		if _, err := exec.LookPath("ghostty"); err == nil {
			return exec.Command("ghostty", append([]string{"-e"}, args...)...).Start()
		}
		return fmt.Errorf("unsupported terminal: %s (set TERM_PROGRAM or use Shift+Enter for current terminal)", term)
	}
}

// CopyToClipboard copies text to macOS clipboard via pbcopy.
func CopyToClipboard(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// ClearClipboard clears the macOS clipboard.
func ClearClipboard() {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader("")
	cmd.Run()
}

// ClearClipboardAfter clears the clipboard after the given duration.
func ClearClipboardAfter(d time.Duration) {
	go func() {
		time.Sleep(d)
		ClearClipboard()
	}()
}

// ConnectNewWindow opens a new terminal window with SSH connection.
func ConnectNewWindow(hostAlias, authMode string) error {
	if err := preparePassword(hostAlias, authMode); err != nil {
		return err
	}
	return openInTerminal(hostAlias)
}

// ConnectCurrentTerminal runs SSH in the current terminal.
func ConnectCurrentTerminal(hostAlias, authMode string) error {
	if err := preparePassword(hostAlias, authMode); err != nil {
		return err
	}

	cmd := exec.Command("ssh", hostAlias)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	return cmd.Run()
}
