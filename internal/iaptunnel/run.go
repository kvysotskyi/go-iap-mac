package iaptunnel

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"

	"github.com/cedws/iapc/iap"
	"golang.org/x/oauth2"
)

// RunListener accepts TCP on the tunnel's local port and forwards each connection through IAP.
func RunListener(ctx context.Context, tunnel *Tunnel, tokenSource *oauth2.TokenSource) {
	tunnel.AddLog(fmt.Sprintf("Starting tunnel to %s in zone %s (remote port %d)", tunnel.VMName, tunnel.Zone, tunnel.RemotePort))

	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", tunnel.LocalPort))
	if err != nil {
		tunnel.Status = "error"
		tunnel.AddLog(fmt.Sprintf("Failed to create listener: %v", err))
		return
	}
	tunnel.Listener = listener
	tunnel.Status = "running"
	tunnel.AddLog(fmt.Sprintf("Listening on 127.0.0.1:%d -> remote:%d", tunnel.LocalPort, tunnel.RemotePort))

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
					tunnel.AddLog(fmt.Sprintf("Accept error: %v", err))
					continue
				}
			}
			tunnel.AddLog(fmt.Sprintf("New connection from %s", conn.RemoteAddr()))
			go HandleConnection(ctx, tunnel, conn, tokenSource)
		}
	}()

	<-ctx.Done()
	tunnel.Status = "stopped"
	tunnel.AddLog("Tunnel stopped")
	listener.Close()
}

// HandleConnection bridges one local TCP connection to IAP.
func HandleConnection(ctx context.Context, tunnel *Tunnel, localConn net.Conn, tokenSource *oauth2.TokenSource) {
	defer localConn.Close()

	opts := []iap.DialOption{
		iap.WithProject(tunnel.ProjectID),
		iap.WithInstance(tunnel.VMName, tunnel.Zone, "nic0"),
		iap.WithPort(fmt.Sprintf("%d", tunnel.RemotePort)),
		iap.WithTokenSource(tokenSource),
	}

	iapConn, err := iap.Dial(ctx, opts...)
	if err != nil {
		tunnel.AddLog(fmt.Sprintf("Failed to dial IAP: %v", err))
		return
	}
	defer iapConn.Close()

	tunnel.AddLog("IAP connection established")

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		io.Copy(iapConn, localConn)
	}()
	go func() {
		defer wg.Done()
		io.Copy(localConn, iapConn)
	}()
	wg.Wait()
	tunnel.AddLog("Connection closed")
}
