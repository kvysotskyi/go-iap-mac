package session

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type linuxSSHLauncher struct{}

func (linuxSSHLauncher) Open(inp PostTunnelInput) error {
	if inp.LocalPort == 0 {
		return fmt.Errorf("tunnel is not running for this connection")
	}
	cmdLine, err := SSHCommandLine(inp.LocalPort, inp.SSHIdentityPath, SSHConnectionUser(inp.Username))
	if err != nil {
		return err
	}
	applScript := fmt.Sprintf("tell application \"Terminal\"\n\tactivate\n\tdo script \"%s\"\nend tell", AppleScriptEscapeDoubleQuoted(cmdLine))
	return exec.Command("osascript", "-e", applScript).Run()
}

// SSHConnectionUser picks SSH username from saved connection or environment defaults.
func SSHConnectionUser(savedUsername string) string {
	if u := strings.TrimSpace(savedUsername); u != "" {
		return u
	}
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return "root"
}

// AppleScriptEscapeDoubleQuoted escapes a string for use inside AppleScript double quotes.
func AppleScriptEscapeDoubleQuoted(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

// SSHCommandLine builds an ssh invocation for localhost through the tunnel port.
func SSHCommandLine(localPort int, sshIdentityPath, user string) (string, error) {
	if localPort == 0 {
		return "", fmt.Errorf("tunnel is not running — start the tunnel first")
	}
	cmd := fmt.Sprintf("ssh -p %d -o StrictHostKeyChecking=accept-new", localPort)
	if p := strings.TrimSpace(sshIdentityPath); p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			cmd += " -i " + strconv.Quote(p)
		}
	}
	cmd += fmt.Sprintf(" %s@127.0.0.1", user)
	return cmd, nil
}
