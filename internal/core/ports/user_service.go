package ports

import (
	"context"

	"walletapi/internal/core/domain"
)

// UserService defines business operations for users.
type UserService interface {
	Register(ctx context.Context, name, email, password string) (*domain.User, error)
	Authenticate(ctx context.Context, email, password string) (*domain.User, error)
}
