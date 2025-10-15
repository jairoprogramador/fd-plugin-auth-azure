package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewListener_Unix_Create(t *testing.T) {
	// --- Caso 1: Creación socket nuevo ---
	goos := "linux"

	listener, err := newListener(goos, nil)
	if err != nil {
		t.Fatalf("newListener(%q) falló: %v", goos, err)
	}

	t.Cleanup(func() {
		addr := listener.Addr().String()
		listener.Close()
		os.Remove(addr)
	})

	if listener.Addr().Network() != "unix" {
		t.Errorf("Se esperaba red 'unix', pero se obtuvo '%s'", listener.Addr().Network())
	}

	addr := listener.Addr().String()
	if !strings.HasSuffix(addr, ".sock") {
		t.Errorf("Se esperaba que la dirección terminara en '.sock', pero fue '%s'", addr)
	}

	if _, err := os.Stat(addr); err != nil {
		t.Errorf("El archivo del socket no fue creado en la ruta '%s': %v", addr, err)
	}
}

func TestNewListener_Unix_Remove(t *testing.T) {
	// --- Caso 2: Limpieza de un socket antiguo ---
	goos := "linux"

	staleSocketPath := filepath.Join(os.TempDir(), "stale-test.sock")
	fileSocket, err := os.Create(staleSocketPath)
	if err != nil {
		t.Fatalf("No se pudo crear el archivo de socket falso: %v", err)
	}
	fileSocket.Close()

	defer func() {
		osRemove = os.Remove
		osStat = os.Stat
		newAddress = func(pid int) string { return fmt.Sprintf("%s/fd-plugin-auth-azure-%d.sock", os.TempDir(), pid) }
	}()

	osRemove = func(name string) error {
		if name != staleSocketPath {
			return fmt.Errorf("se intentó borrar un archivo inesperado: %s", name)
		}
		return os.Remove(name)
	}
	newAddress = func(int) string { return staleSocketPath }

	listener, err := newListener(goos, nil)
	if err != nil {
		t.Fatalf("newListener con socket antiguo falló: %v", err)
	}

	t.Cleanup(func() {
		addr := listener.Addr().String()
		listener.Close()
		os.Remove(addr)
	})

	if listener.Addr().String() != staleSocketPath {
		t.Errorf("Se esperaba que el listener usara la ruta '%s', pero usa '%s'", staleSocketPath, listener.Addr().String())
	}
}

func TestNewListener_Windows(t *testing.T) {
	goos := "windows"

	listener, err := newListener(goos, nil)
	if err != nil {
		t.Fatalf("newListener(%q) falló: %v", goos, err)
	}
	t.Cleanup(func() {
		listener.Close()
	})

	if listener.Addr().Network() != "tcp" {
		t.Errorf("Se esperaba red 'tcp', pero se obtuvo '%s'", listener.Addr().Network())
	}

	if !strings.Contains(listener.Addr().String(), "127.0.0.1:") {
		t.Errorf("Se esperaba una dirección TCP/IP de loopback, pero se obtuvo '%s'", listener.Addr().String())
	}
}
