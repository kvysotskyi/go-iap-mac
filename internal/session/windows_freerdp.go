package session

import (
	"fmt"
	"strings"
)

type windowsFreeRDPLauncher struct{}

func (windowsFreeRDPLauncher) Open(inp PostTunnelInput) error {
	if inp.LocalPort == 0 {
		return fmt.Errorf("tunnel is not running for this connection")
	}

	freerdpPath := ResolveSDLFreeRDPPath()
	if freerdpPath == "" {
		return fmt.Errorf("FreeRDP (sdl-freerdp) not found. Please install it (e.g., 'brew install freerdp' on macOS).")
	}

	password := strings.TrimRight(inp.RDPPassword, "\r\n")
	userSpec := inp.RDPUserSpec
	if userSpec == "" {
		userSpec = FixRDPUserSpec(inp.Username)
	}

	args := BuildFreeRDPArgs(inp.LocalPort, userSpec, password, inp.ProjectID, inp.InstanceName, inp.FreeRDPW, inp.FreeRDPH)

	var onLog func(string)
	if inp.OnFreeRDPLog != nil {
		onLog = inp.OnFreeRDPLog
	}

	if err := StartFreeRDPDetached(freerdpPath, args, onLog); err != nil {
		return err
	}
	if onLog != nil {
		onLog(fmt.Sprintf("[FreeRDP] password len=%d", len(password)))
	}
	return nil
}
