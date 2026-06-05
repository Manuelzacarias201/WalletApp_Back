package mysql

import (
	"context"
	"database/sql"
	"time"

	"walletapi/internal/core/domain"
	"walletapi/internal/core/ports"
)

type mysqlTransactionRepository struct {
	db *sql.DB
}

func NewMySQLTransactionRepository(db *sql.DB) ports.TransactionRepository {
	return &mysqlTransactionRepository{db: db}
}

func (r *mysqlTransactionRepository) GetByUser(ctx context.Context, userID int64) ([]*domain.Transaction, error) {
	query := `SELECT id, user_id, amount, type, category, description, date, created_at FROM transactions WHERE user_id = ? ORDER BY date DESC`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		var date time.Time
		if err := rows.Scan(&t.ID, &t.UserID, &t.Amount, &t.Type, &t.Category, &t.Description, &date, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Date = date
		out = append(out, &t)
	}
	return out, nil
}

func (r *mysqlTransactionRepository) GetByID(ctx context.Context, id int64) (*domain.Transaction, error) {
	query := `SELECT id, user_id, amount, type, category, description, date, created_at FROM transactions WHERE id = ? LIMIT 1`
	row := r.db.QueryRowContext(ctx, query, id)
	var t domain.Transaction
	var date time.Time
	if err := row.Scan(&t.ID, &t.UserID, &t.Amount, &t.Type, &t.Category, &t.Description, &date, &t.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	t.Date = date
	return &t, nil
}

func (r *mysqlTransactionRepository) Create(ctx context.Context, tx *domain.Transaction) (*domain.Transaction, error) {
	query := `INSERT INTO transactions (user_id, amount, type, category, description, date, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query, tx.UserID, tx.Amount, tx.Type, tx.Category, tx.Description, tx.Date, tx.CreatedAt)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	tx.ID = id
	return tx, nil
}

func (r *mysqlTransactionRepository) Update(ctx context.Context, tx *domain.Transaction) (*domain.Transaction, error) {
	query := `UPDATE transactions SET amount = ?, type = ?, category = ?, description = ?, date = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, tx.Amount, tx.Type, tx.Category, tx.Description, tx.Date, tx.ID)
	if err != nil {
		return nil, err
	}
	return tx, nil
}

func (r *mysqlTransactionRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM transactions WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
