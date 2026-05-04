package iaptunnel

import (
	"fmt"
	"net"
)

// PickEphemeralLocalPort binds to 127.0.0.1:0 repeatedly until isSuitable(port) returns true.
// isSuitable typically checks that the port is not already claimed by the app's tunnel registry.
func PickEphemeralLocalPort(isSuitable func(port int) bool) (int, error) {
	for attempts := 0; attempts < 10; attempts++ {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return 0, err
		}
		port := listener.Addr().(*net.TCPAddr).Port
		listener.Close()
		if isSuitable(port) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("failed to find free port after multiple attempts")
}
