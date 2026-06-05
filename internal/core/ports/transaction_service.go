package ports

import (
	"context"

	"walletapi/internal/core/domain"
)

// TransactionService defines business operations for transactions.
type TransactionService interface {
	ListByUser(ctx context.Context, userID int64) ([]*domain.Transaction, error)
	Get(ctx context.Context, id int64) (*domain.Transaction, error)
	Create(ctx context.Context, userID int64, tx *domain.Transaction) (*domain.Transaction, error)
	Update(ctx context.Context, userID int64, tx *domain.Transaction) (*domain.Transaction, error)
	Delete(ctx context.Context, userID int64, id int64) error
}
