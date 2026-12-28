package service

import (
	"context"

	"github.com/yourusername/go-wallets/internal/wallet/model"
	"github.com/yourusername/go-wallets/internal/wallet/repository"
)

type WalletService interface {
	GetWalletByUserID(ctx context.Context, userID string) (*model.Wallet, error)
}

type walletService struct {
	repo repository.WalletRepository
}

func NewWalletService(walletRepo repository.WalletRepository) WalletService {
	return &walletService{repo: walletRepo}
}


func (s *walletService) GetWalletByUserID(ctx context.Context, userID string) (*model.Wallet, error) {
	wallet, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return wallet, nil
}
