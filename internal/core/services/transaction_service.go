package services

import (
	"context"
	"errors"
	"time"

	"walletapi/internal/core/domain"
	"walletapi/internal/core/ports"
)

var (
	ErrAmountZero = errors.New("amount must be non-zero")
	ErrNotFound   = errors.New("transaction not found")
	ErrForbidden  = errors.New("operation forbidden")
)

type transactionService struct {
	repo ports.TransactionRepository
}

func NewTransactionService(r ports.TransactionRepository) ports.TransactionService {
	return &transactionService{repo: r}
}

func (s *transactionService) ListByUser(ctx context.Context, userID int64) ([]*domain.Transaction, error) {
	return s.repo.GetByUser(ctx, userID)
}

func (s *transactionService) Get(ctx context.Context, id int64) (*domain.Transaction, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *transactionService) Create(ctx context.Context, userID int64, tx *domain.Transaction) (*domain.Transaction, error) {
	if tx.Amount == 0 {
		return nil, ErrAmountZero
	}
	tx.UserID = userID
	if tx.CreatedAt.IsZero() {
		tx.CreatedAt = time.Now()
	}
	return s.repo.Create(ctx, tx)
}

func (s *transactionService) Update(ctx context.Context, userID int64, tx *domain.Transaction) (*domain.Transaction, error) {
	existing, err := s.repo.GetByID(ctx, tx.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}
	if existing.UserID != userID {
		return nil, ErrForbidden
	}
	if tx.Amount == 0 {
		return nil, ErrAmountZero
	}
	// preserve ownership and createdAt
	tx.UserID = userID
	tx.CreatedAt = existing.CreatedAt
	return s.repo.Update(ctx, tx)
}

func (s *transactionService) Delete(ctx context.Context, userID int64, id int64) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	if existing.UserID != userID {
		return ErrForbidden
	}
	return s.repo.Delete(ctx, id)
}
