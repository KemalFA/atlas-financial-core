package transfer

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) FindByIdempotencyKey(ctx context.Context, transfer Transfer) (Transfer, error) {
	if transfer.IdempotencyKey == "" {
		return Transfer{}, ErrIdempotencyKeyMissing
	}

	if transfer.AccountSenderID == transfer.AccountReceiverID {
		return Transfer{}, ErrSameAccountID
	}

	if transfer.Amount <= 0 {
		return Transfer{}, ErrInvalidAmount
	}

	data, err := s.repo.FindByIdempotencyKey(ctx, transfer)
	if err != nil {
		return data, err
	}

	if data.AccountSenderID != transfer.AccountSenderID {
		return Transfer{}, ErrSenderIdNotMatch
	}

	if data.AccountReceiverID != transfer.AccountReceiverID {
		return Transfer{}, ErrReceiverIdNotMatch
	}

	if data.Amount != transfer.Amount {
		return Transfer{}, ErrAmountNotMatch
	}

	if data.Purpose != transfer.Purpose {
		return Transfer{}, ErrPurposeNotMatch
	}
	return data, nil
}

func (s *Service) ExecuteTransfer(ctx context.Context, transfer Transfer) (Transfer, error) {
	trimmedPurpose := strings.TrimSpace(transfer.Purpose)
	if err := uuid.Validate(transfer.AccountSenderID); err != nil {
		return Transfer{}, ErrInvalidUUID
	}

	if err := uuid.Validate(transfer.AccountReceiverID); err != nil {
		return Transfer{}, ErrInvalidUUID
	}

	if len(trimmedPurpose) > 100 {
		return Transfer{}, ErrInvalidPurpose
	}

	if trimmedPurpose == "" {
		return Transfer{}, ErrInvalidPurpose
	}

	data, err := s.FindByIdempotencyKey(ctx, transfer)
	if err == nil {
		return data, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		res, err := s.repo.ExecuteTransfer(ctx, transfer)
		if errors.Is(err, ErrDuplicateIdempotencyKey) {
			return s.FindByIdempotencyKey(ctx, transfer)
		}
		return res, err
	}

	return Transfer{}, err
}
