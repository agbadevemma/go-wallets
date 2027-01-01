package repository

import (
	"context"
	"database/sql"

	"github.com/yourusername/go-wallets/internal/ledger/model"
)

type LedgerEntryRepository interface {
	Create(ctx context.Context, tx *sql.Tx, entry *model.LedgerEntry) error
	GetBalanceByWalletID(ctx context.Context, walletID string) (float64, error)
	GetEntriesByWalletID(ctx context.Context, walletID string) ([]*model.LedgerEntry, error)
}
type mysqlLedgerRepository struct {
	db *sql.DB
}

func NewMysqlLedgerRepository(db *sql.DB) LedgerEntryRepository {
	return &mysqlLedgerRepository{db: db}
}

func (r *mysqlLedgerRepository) Create(ctx context.Context, tx *sql.Tx, entry *model.LedgerEntry) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO ledger_entries (id, wallet_id,transaction_id, amount, entry_type) VALUES (?, ?, ?, ?, ?, ?)", entry.ID, entry.WalletID, entry.TransactionID, entry.Amount, entry.EntryType)

	return err
}

func (r *mysqlLedgerRepository) GetBalanceByWalletID(ctx context.Context, walletID string) (float64, error) {
	query := `SELECT COALESCE(SUM(CASE WHEN entry_type = 'credit' THEN amount ELSE 0 END), 0) - COALESCE(SUM(CASE WHEN entry_type= 'debit' THEN amount ELSE 0 END), 0) FROM ledger_entries WHERE wallet_id=?`

	var balance float64
	err := r.db.QueryRowContext(ctx, query, walletID).Scan(&balance)

	if err != nil {
		return 0.0, err
	}

	return balance, nil
}

func (r *mysqlLedgerRepository) GetEntriesByWalletID(ctx context.Context, walletID string) ([]*model.LedgerEntry, error) {
	query := `SELECT id, wallet_id, transaction_id, amount, entry_type FROM ledger_entries WHERE wallet_id=?`

	var entries []*model.LedgerEntry
	rows, err := r.db.QueryContext(ctx, query, walletID)
	if err != nil {
		return nil, err

	}
	defer rows.Close()

	for rows.Next() {
		var entry model.LedgerEntry
		err := rows.Scan(&entry.ID, &entry.WalletID, &entry.TransactionID, &entry.Amount, &entry.EntryType)
		if err != nil {
			return nil, err
		}
		entries = append(entries,&entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}
