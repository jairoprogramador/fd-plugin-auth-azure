package core

import (
	"context"
	"log/slog"
	"time"

	"github.com/jairoprogramador/fd-plugin-auth-azure/internal/fdplugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AzureAuthPlugin struct {
	fdplugin.UnimplementedAuthServiceServer
	logger *slog.Logger
}

func NewAzureAuthPlugin(logger *slog.Logger) *AzureAuthPlugin {
	return &AzureAuthPlugin{
		logger: logger,
	}
}

func (p *AzureAuthPlugin) Authenticate(_ context.Context, req *fdplugin.AuthenticateRequest) (*fdplugin.AuthenticateResponse, error) {
	cfg := req.Config

	if cfg == nil {
		return nil, status.Error(codes.InvalidArgument, "el campo 'config' es requerido")
	}
	if cfg.ClientId == "" {
		return nil, status.Error(codes.InvalidArgument, "el campo 'config.client_id' es requerido")
	}
	if cfg.ClientSecret == "" {
		return nil, status.Error(codes.InvalidArgument, "el campo 'config.client_secret' es requerido")
	}

	tenantID, ok := cfg.Extra["tenant_id"]
	if !ok || tenantID == "" {
		return nil, status.Error(codes.InvalidArgument, "la llave 'tenant_id' es requerida en el mapa 'config.extra' para este proveedor")
	}

	region := cfg.Extra["region"]

	p.logger.Info("Iniciando proceso de autenticación con Azure",
		"tenant_id", tenantID,
		"region", region,
		"client_id", cfg.ClientId,
	)

	token := &fdplugin.AuthToken{
		AccessToken:   "eyJhbGciOiFakeToken123",
		RefreshToken:  "refresh_abc",
		TokenType:     "Bearer",
		ExpiresAtUnix: time.Now().Add(1 * time.Hour).Unix(),
		Metadata: map[string]string{
			"provider": "azure",
			"tenant":   tenantID,
		},
	}
	return &fdplugin.AuthenticateResponse{Token: token}, nil
}

func (p *AzureAuthPlugin) Validate(_ context.Context, req *fdplugin.ValidateRequest) (*fdplugin.ValidateResponse, error) {
	if req.Token == nil {
		return nil, status.Error(codes.InvalidArgument, "el campo 'token' es requerido")
	}

	valid := time.Now().Unix() < req.Token.ExpiresAtUnix
	p.logger.Info("Validando token", "is_valid", valid, "expires_at", req.Token.ExpiresAtUnix)
	return &fdplugin.ValidateResponse{Valid: valid, Reason: ""}, nil
}

func (p *AzureAuthPlugin) Refresh(_ context.Context, req *fdplugin.RefreshRequest) (*fdplugin.RefreshResponse, error) {
	if req.Config == nil {
		return nil, status.Error(codes.InvalidArgument, "el campo 'config' es requerido")
	}
	if req.Token == nil {
		return nil, status.Error(codes.InvalidArgument, "el campo 'token' es requerido")
	}

	p.logger.Info("Iniciando renovación de token", "client_id", req.Config.ClientId)

	newToken := req.Token
	newToken.AccessToken = "eyJhbGciOiRefreshedToken456"
	newToken.ExpiresAtUnix = time.Now().Add(1 * time.Hour).Unix()
	return &fdplugin.RefreshResponse{NewToken: newToken}, nil
}
