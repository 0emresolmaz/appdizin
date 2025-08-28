package ports

import (
	"context"

	"github.com/Nerzal/gocloak/v13"
	"github.com/coreos/go-oidc"
)

type IAuthService interface {
	VerifyToken(ctx context.Context, rawToken string) (*oidc.IDToken, error)
	RefreshToken(ctx context.Context, refreshToken string) (*gocloak.JWT, error)
	Logout(ctx context.Context, refreshToken string) error
}
