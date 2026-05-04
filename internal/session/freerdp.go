package session

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ResolveSDLFreeRDPPath returns the path to sdl-freerdp, or empty if not found.
func ResolveSDLFreeRDPPath() string {
	freerdpPath, err := exec.LookPath("sdl-freerdp")
	if err == nil && freerdpPath != "" {
		return freerdpPath
	}
	for _, p := range []string{
		"/opt/homebrew/bin/sdl-freerdp",
		"/usr/local/bin/sdl-freerdp",
		"/usr/bin/sdl-freerdp",
	} {
		if _, statErr := os.Stat(p); statErr == nil {
			return p
		}
	}
	return ""
}

// FreeRDPInstalled reports whether sdl-freerdp is available and its path.
func FreeRDPInstalled() (path string, ok bool) {
	p := ResolveSDLFreeRDPPath()
	return p, p != ""
}

// BuildFreeRDPArgs produces arguments for sdl-freerdp from connection parameters.
func BuildFreeRDPArgs(localPort int, userSpec, password, projectID, instanceName string, w, h int) []string {
	return []string{
		fmt.Sprintf("/v:127.0.0.1:%d", localPort),
		fmt.Sprintf("/u:%s", userSpec),
		fmt.Sprintf("/p:%s", password),
		fmt.Sprintf("/title:IAP: %s ->%s:%s", projectID, instanceName, userSpec),
		"/dynamic-resolution",
		"/clipboard",
		"/sound",
		"/gfx",
		fmt.Sprintf("/w:%d", w),
		fmt.Sprintf("/h:%d", h),
		"/network:auto",
		"/cert:ignore",
	}
}

// StartFreeRDPDetached starts sdl-freerdp and returns when the process is clearly interactive
// or exits quickly with an error (same semantics as the original App implementation).
func StartFreeRDPDetached(freerdpPath string, args []string, onLog func(line string)) error {
	cmd := exec.Command(freerdpPath, args...)
	cmd.Env = os.Environ()

	var stdout, stderr io.ReadCloser
	if onLog != nil {
		stdout, _ = cmd.StdoutPipe()
		stderr, _ = cmd.StderrPipe()
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	if onLog != nil {
		logPipe := func(prefix string, r io.Reader) {
			s := bufio.NewScanner(r)
			buf := make([]byte, 0, 64*1024)
			s.Buffer(buf, 1024*1024)
			for s.Scan() {
				onLog(prefix + s.Text())
			}
			if scanErr := s.Err(); scanErr != nil {
				onLog(prefix + "scan error: " + scanErr.Error())
			}
		}
		if stdout != nil {
			go logPipe("[FreeRDP] ", stdout)
		}
		if stderr != nil {
			go logPipe("[FreeRDP-ERR] ", stderr)
		}
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("FreeRDP exited immediately: %v (check logs for details)", err)
		}
		return nil
	case <-time.After(800 * time.Millisecond):
		return nil
	}
}

// FixRDPUserSpec ensures a local-style Windows username for FreeRDP when no domain is given.
func FixRDPUserSpec(username string) string {
	userSpec := username
	if !strings.Contains(userSpec, `\`) && !strings.Contains(userSpec, `@`) {
		userSpec = ".\\" + userSpec
	}
	return userSpec
}
