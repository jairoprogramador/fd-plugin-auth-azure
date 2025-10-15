package main

import (
	"io"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"google.golang.org/grpc"

	"github.com/jairoprogramador/fd-plugin-auth-azure/internal/core"
	"github.com/jairoprogramador/fd-plugin-auth-azure/internal/fdplugin"
	"github.com/jairoprogramador/fd-plugin-auth-azure/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	listener, err := server.NewListener()
	if err != nil {
		slog.Error("Error al crear el listener", "error", err)
		os.Exit(1)
	}

	grpcServer := grpc.NewServer()
	authPlugin := core.NewAzureAuthPlugin(logger)
	fdplugin.RegisterAuthServiceServer(grpcServer, authPlugin)

	// --- Lógica de Apagado Robusto ---

	// 'shutdownOnce' asegura que la lógica de apagado se ejecute solo una vez.
	var shutdownOnce sync.Once
	// 'shutdownComplete' nos permite esperar a que el apagado termine antes de salir.
	shutdownComplete := make(chan struct{})

	// 'shutdown' encapsula toda la lógica de apagado.
	shutdown := func() {
		slog.Info("Iniciando cierre seguro del servidor...")

		// Detiene el servidor gRPC de forma segura.
		grpcServer.GracefulStop()
		slog.Info("Servidor gRPC detenido.")

		// Si es un socket Unix, lo eliminamos.
		if listener.Addr().Network() == "unix" {
			socketPath := listener.Addr().String()
			os.Remove(socketPath)
			slog.Info("Socket de Unix eliminado", "path", socketPath)
		}

		// Señalamos que el apagado ha terminado.
		close(shutdownComplete)
	}

	// Goroutine 1: Escucha señales del sistema operativo (Ctrl+C, etc.).
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		s := <-quit
		slog.Info("Recibida señal de apagado del sistema", "signal", s.String())
		shutdownOnce.Do(shutdown)
	}()

	// Goroutine 2: Escucha el cierre de stdin (el proceso padre ha muerto).
	go func() {
		// Esta llamada bloquea hasta que stdin se cierra.
		io.Copy(io.Discard, os.Stdin)
		slog.Info("Stdin cerrado (proceso padre terminado). Iniciando apagado.")
		shutdownOnce.Do(shutdown)
	}()

	slog.Info("Servidor gRPC iniciado.")
	if err := server.Run(grpcServer, listener); err != nil {
		// Este error es normal durante un cierre seguro.
		slog.Info("El servidor gRPC ha finalizado su ejecución", "error", err)
	}

	// Esperamos a que la rutina de apagado nos diga que ha terminado todo.
	<-shutdownComplete
	slog.Info("Apagado completado. Saliendo.")
}
