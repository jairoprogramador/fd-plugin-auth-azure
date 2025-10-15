package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"runtime"

	"google.golang.org/grpc"
)

func Run(s *grpc.Server, lis net.Listener) error {
	log.Printf("Servidor gRPC escuchando en %s", lis.Addr().String())
	return s.Serve(lis)
}

func NewListener() (net.Listener, error) {
	return newListener(runtime.GOOS, os.Stdout)
}

func newListener(goos string, out io.Writer) (net.Listener, error) {
	var listener net.Listener
	var err error

	switch goos {
	case "windows":
		listener, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, fmt.Errorf("failed to listen on tcp port for windows: %w", err)
		}

		if out != nil {
			if err := printAddress(out, listener, goos); err != nil {
				listener.Close()
				return nil, err
			}
		}

	default:
		network := "unix"
		address := newAddress(os.Getpid())

		if _, err := osStat(address); err == nil {
			if err := osRemove(address); err != nil {
				return nil, fmt.Errorf("failed to remove stale socket file %s: %w", address, err)
			}
		}

		listener, err = net.Listen(network, address)
		if err != nil {
			return nil, fmt.Errorf("failed to listen on unix socket %s: %w", address, err)
		}

		if out != nil {
			if err := printAddress(out, listener, goos); err != nil {
				listener.Close()
				return nil, err
			}
		}
	}

	return listener, nil
}

func printAddress(out io.Writer, lis net.Listener, goos string) error {
	var addr string
	if goos == "windows" {
		addr = fmt.Sprintf("%d", lis.Addr().(*net.TCPAddr).Port)
	} else {
		addr = lis.Addr().String()
	}

	if _, err := fmt.Fprintln(out, addr); err != nil {
		return fmt.Errorf("failed to print address to output: %w", err)
	}

	if file, ok := out.(*os.File); ok {
		if err := file.Sync(); err != nil {
			return fmt.Errorf("failed to sync output: %w", err)
		}
	}
	return nil
}

var (
	osRemove   = os.Remove
	osStat     = os.Stat
	newAddress = func(pid int) string { return fmt.Sprintf("%s/fd-plugin-auth-azure-%d.sock", os.TempDir(), pid) }
)
