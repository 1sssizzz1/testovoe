package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrWalletNotFound    = errors.New("wallet not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
)

type WalletRepo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *WalletRepo {
	return &WalletRepo{pool: pool}
}

func (r *WalletRepo) Balance(ctx context.Context, id uuid.UUID) (int64, error) {
	var balance int64
	err := r.pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE id = $1`, id).Scan(&balance)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return 0, ErrWalletNotFound
	case err != nil:
		return 0, err
	}
	return balance, nil
}

// Deposit credits the wallet and lazily creates it on the first operation.
// It's a single statement on purpose: Postgres grabs the row lock for the
// duration, so a burst of concurrent deposits on the same wallet just lines
// up behind that lock instead of clobbering each other.
func (r *WalletRepo) Deposit(ctx context.Context, id uuid.UUID, amount int64) (int64, error) {
	var balance int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO wallets (id, balance) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET balance = wallets.balance + EXCLUDED.balance
		RETURNING balance`, id, amount).Scan(&balance)
	if err != nil {
		return 0, err
	}
	return balance, nil
}

func (r *WalletRepo) Withdraw(ctx context.Context, id uuid.UUID, amount int64) (int64, error) {
	var balance int64
	err := r.pool.QueryRow(ctx, `
		UPDATE wallets SET balance = balance - $2
		WHERE id = $1 AND balance >= $2
		RETURNING balance`, id, amount).Scan(&balance)
	if errors.Is(err, pgx.ErrNoRows) {
		// nothing got updated - the wallet is either missing or out of money
		return 0, r.classifyMiss(ctx, id)
	}
	if err != nil {
		return 0, err
	}
	return balance, nil
}

func (r *WalletRepo) classifyMiss(ctx context.Context, id uuid.UUID) error {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM wallets WHERE id = $1)`, id).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return ErrWalletNotFound
	}
	return ErrInsufficientFunds
}
