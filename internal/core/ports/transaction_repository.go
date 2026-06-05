package ports

import (
	"context"

	"walletapi/internal/core/domain"
)

// TransactionRepository defines persistence operations for transactions.
type TransactionRepository interface {
	GetByUser(ctx context.Context, userID int64) ([]*domain.Transaction, error)
	GetByID(ctx context.Context, id int64) (*domain.Transaction, error)
	Create(ctx context.Context, tx *domain.Transaction) (*domain.Transaction, error)
	Update(ctx context.Context, tx *domain.Transaction) (*domain.Transaction, error)
	Delete(ctx context.Context, id int64) error
}
