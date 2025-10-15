package core

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/jairoprogramador/fd-plugin-auth-azure/internal/fdplugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func newTestPlugin() *AzureAuthPlugin {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	return NewAzureAuthPlugin(logger)
}

func TestAuthenticate_Success(t *testing.T) {
	plugin := newTestPlugin()
	ctx := context.Background()

	req := &fdplugin.AuthenticateRequest{
		Config: &fdplugin.AuthConfig{
			ClientId:     "test-client-id",
			ClientSecret: "test-client-secret",
			Extra: map[string]string{
				"tenant_id": "test-tenant-id",
			},
		},
	}

	res, err := plugin.Authenticate(ctx, req)

	if err != nil {
		t.Fatalf("Authenticate() devolvió un error inesperado: %v", err)
	}

	if res == nil {
		t.Fatal("Authenticate() devolvió una respuesta nula")
	}

	if res.Token == nil {
		t.Fatal("Authenticate() devolvió un token nulo")
	}

	if res.Token.AccessToken == "" {
		t.Error("El access_token del token devuelto está vacío")
	}
}

func TestAuthenticate_InvalidArguments(t *testing.T) {
	plugin := newTestPlugin()
	ctx := context.Background()

	testCases := []struct {
		name        string
		req         *fdplugin.AuthenticateRequest
	}{
		{
			name:        "Config nulo",
			req:         &fdplugin.AuthenticateRequest{Config: nil},
		},
		{
			name: "ClientID vacío",
			req: &fdplugin.AuthenticateRequest{
				Config: &fdplugin.AuthConfig{ClientSecret: "secret", Extra: map[string]string{"tenant_id": "tenant"}},
			},
		},
		{
			name: "ClientSecret vacío",
			req: &fdplugin.AuthenticateRequest{
				Config: &fdplugin.AuthConfig{ClientId: "id", Extra: map[string]string{"tenant_id": "tenant"}},
			},
		},
		{
			name: "TenantID no presente en extra",
			req: &fdplugin.AuthenticateRequest{
				Config: &fdplugin.AuthConfig{ClientId: "id", ClientSecret: "secret", Extra: map[string]string{}},
			},
		},
		{
			name: "TenantID vacío en extra",
			req: &fdplugin.AuthenticateRequest{
				Config: &fdplugin.AuthConfig{ClientId: "id", ClientSecret: "secret", Extra: map[string]string{"tenant_id": ""}},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := plugin.Authenticate(ctx, tc.req)

			if err == nil {
				t.Fatal("Se esperaba un error, pero no se obtuvo ninguno")
			}

			st, ok := status.FromError(err)
			if !ok {
				t.Fatalf("El error devuelto no es un error de status gRPC: %v", err)
			}

			if st.Code() != codes.InvalidArgument {
				t.Errorf("Se esperaba el código de error %v, pero se obtuvo %v", codes.InvalidArgument, st.Code())
			}
		})
	}
}
