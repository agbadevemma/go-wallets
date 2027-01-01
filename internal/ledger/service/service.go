package service

import (
	"context"

	"github.com/yourusername/go-wallets/internal/ledger/model"
	"github.com/yourusername/go-wallets/internal/ledger/repository"
	walletRepo "github.com/yourusername/go-wallets/internal/wallet/repository"
)

type LedgerService interface {
	ReconcileWalletBalance(ctx context.Context, walletID string) (bool, float64, error)
	GetMutationHistory(ctx context.Context, walletID string) ([]*model.LedgerEntry, error)
}
type ledgerService struct {
	repo       repository.LedgerEntryRepository
	walletRepo walletRepo.WalletRepository
}

func NewLedgerService(lRepo repository.LedgerEntryRepository, wRepo walletRepo.WalletRepository) *ledgerService {
	return &ledgerService{repo: lRepo, walletRepo: wRepo}
}

func (s *ledgerService) ReconcileWalletBalance(ctx context.Context, walletID string) (bool, float64, float64, error) {

	wallet, err := s.walletRepo.GetByUserID(ctx, walletID)
	if err != nil {
		return false, 0.0, 0.0, err
	}
	calculateBalance, err := s.repo.GetBalanceByWalletID(ctx, walletID)
	if err != nil {
		return false, 0.0, 0.0, err
	}
	isConsistent := wallet.Balance == calculateBalance
	

	return isConsistent , wallet.Balance, calculateBalance, nil
}


func (s *ledgerService) GetMutationHistory (ctx context.Context, userID string)([]*model.LedgerEntry, error){

	wallet, err:= s.walletRepo.GetByUserID(ctx, userID)
	if err !=nil{
		return  nil, err
	}
	return  s.repo.GetEntriesByWalletID(ctx, wallet.ID )
}