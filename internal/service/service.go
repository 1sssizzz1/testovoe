package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

const (
	Deposit  = "DEPOSIT"
	Withdraw = "WITHDRAW"
)

var (
	ErrInvalidAmount    = errors.New("amount must be positive")
	ErrUnknownOperation = errors.New("unknown operation type")
)

type Repository interface {
	Deposit(ctx context.Context, id uuid.UUID, amount int64) (int64, error)
	Withdraw(ctx context.Context, id uuid.UUID, amount int64) (int64, error)
	Balance(ctx context.Context, id uuid.UUID) (int64, error)
}

type Wallet struct {
	repo Repository
}

func New(repo Repository) *Wallet {
	return &Wallet{repo: repo}
}

func (w *Wallet) Apply(ctx context.Context, id uuid.UUID, op string, amount int64) (int64, error) {
	if amount <= 0 {
		return 0, ErrInvalidAmount
	}
	switch op {
	case Deposit:
		return w.repo.Deposit(ctx, id, amount)
	case Withdraw:
		return w.repo.Withdraw(ctx, id, amount)
	default:
		return 0, ErrUnknownOperation
	}
}

func (w *Wallet) Balance(ctx context.Context, id uuid.UUID) (int64, error) {
	return w.repo.Balance(ctx, id)
}
