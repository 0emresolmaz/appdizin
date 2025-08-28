package services

import (
	"context"
	"fmt"
	"uygulamadizini/internal/app/ports"
	"uygulamadizini/pkg/config"

	"github.com/Nerzal/gocloak/v13"
	"github.com/coreos/go-oidc"
)

type AuthService struct {
	verifier *oidc.IDTokenVerifier
	client   *gocloak.GoCloak
	cfg      *config.Config
}

func NewAuthService(cfg *config.Config) (*AuthService, error) {
	provider, err := oidc.NewProvider(context.Background(), fmt.Sprintf("%s/realms/%s", cfg.KeycloakAuthServer, cfg.KeycloakRealm))
	if err != nil {
		return nil, err
	}

	config := &oidc.Config{
		ClientID: cfg.KeycloakClientID,
	}

	client := gocloak.NewClient(cfg.KeycloakAuthServer)

	return &AuthService{
		verifier: provider.Verifier(config),
		client:   client,
		cfg:      cfg,
	}, nil
}

func (a *AuthService) VerifyToken(ctx context.Context, rawToken string) (*oidc.IDToken, error) {
	return a.verifier.Verify(ctx, rawToken)
}

// Refresh access token using refresh token
func (a *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*gocloak.JWT, error) {
	token, err := a.client.RefreshToken(ctx, refreshToken, a.cfg.KeycloakClientID, a.cfg.KeycloakSecret, a.cfg.KeycloakRealm)
	if err != nil {
		return nil, err
	}
	return token, nil
}

func (a *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return a.client.Logout(
		ctx,
		a.cfg.KeycloakClientID,
		a.cfg.KeycloakSecret,
		a.cfg.KeycloakRealm,
		refreshToken,
	)
}

// compile-time check
// interface’i implement ettiğini garanti altına almak için
var _ ports.IAuthService = (*AuthService)(nil)
