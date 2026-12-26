package repository

import (
	"context"
	"database/sql"

	"github.com/yourusername/go-wallets/internal/wallet/model"
)

type WalletRepository interface {
	CreateWalletTx(ctx context.Context, tx *sql.Tx, wallet *model.Wallet) error
	GetByUserID(ctx context.Context, userID string) (*model.Wallet, error)	
	// UpdateWalletTx(ctx context.Context, tx *sql.Tx, walletID string, amount decimal.Decimal, currentVersion int) error
	// GetByEmail(ctx context.Context, email string) (*model.WalletInquiry, error)
	// GetWalletByEmail(ctx context.Context, email string) (*model.Wallet, error)
}

type mysqlWalletRepository struct {
	db *sql.DB
}

func NewMysqlWalletRepository(db *sql.DB) WalletRepository {
	return &mysqlWalletRepository{db: db}
}

func (r *mysqlWalletRepository) CreateWalletTx(ctx context.Context, tx *sql.Tx, wallet *model.Wallet) error {
	query := `INSERT INTO wallets (id, user_id, balance, currency, status, version, is_active, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := tx.ExecContext(ctx, query,
		wallet.ID,
		wallet.UserID,
		wallet.Balance,
		wallet.Currency,
		wallet.Status,
		wallet.Version,
		wallet.IsActive,
		wallet.CreatedAt,
		wallet.UpdatedAt,
	)
	return err
}

func (r *mysqlWalletRepository) GetByUserID(ctx context.Context, userID string) (*model.Wallet, error) {
	query := `SELECT id, user_id, balance, currency, status, version, is_active, created_at, updated_at 
			  FROM wallets WHERE user_id = ?`

	row := r.db.QueryRowContext(ctx, query, userID)

	var wallet model.Wallet
	err := row.Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.Balance,
		&wallet.Currency,
		&wallet.Status,
		&wallet.Version,
		&wallet.IsActive,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No wallet found for the user
		}
		return nil, err
	}

	return &wallet, nil
}
