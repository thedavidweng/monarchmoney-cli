package cache

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"
)

var errEmptySlice = errors.New("empty slice found")

type Store struct {
	db *sql.DB
}

var (
	mkdirAll = os.MkdirAll
	openDB   = func(path string) (*sql.DB, error) {
		return sql.Open("sqlite3", path)
	}
)
var migrateStore = Migrate

func NewStore(path string) (*Store, error) {
	return openStore(path, migrateStore)
}

func RebuildStore(path string) (*Store, error) {
	return openStore(path, Rebuild)
}

func openStore(path string, migrate func(*sql.DB) error) (*Store, error) {
	dir := filepath.Dir(path)
	if err := mkdirAll(dir, 0o700); err != nil {
		return nil, err
	}

	db, err := openDB(path)
	if err != nil {
		return nil, err
	}

	// Enable WAL so a read (e.g. cache search) is safe while a cache sync writes.
	// This first statement also forces the database file to exist, so its
	// permissions can be locked down before any data is written.
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA synchronous=NORMAL"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA busy_timeout=5000"); err != nil {
		_ = db.Close()
		return nil, err
	}

	if err := os.Chmod(path, 0o600); err != nil {
		_ = db.Close()
		return nil, err
	}

	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) SaveAccounts(accounts []Account) error {
	if len(accounts) == 0 {
		return errEmptySlice
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	insertStmt, err := tx.Prepare(`INSERT OR REPLACE INTO accounts
		(id, display_name, account_type, type_group, display_balance, current_balance, is_manual, is_hidden, is_closed, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer func() { _ = insertStmt.Close() }()
	for i := range accounts {
		a := &accounts[i]
		if _, err := insertStmt.Exec(a.ID, a.DisplayName, a.AccountType, a.TypeGroup, a.DisplayBalance, a.CurrentBalance,
			boolToInt(a.IsManual), boolToInt(a.IsHidden), boolToInt(a.IsClosed), a.UpdatedAt.UTC().Format(time.RFC3339)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) SaveTransactions(txs []Transaction) error {
	if len(txs) == 0 {
		return errEmptySlice
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	insertTx, err := tx.Prepare(`INSERT OR REPLACE INTO transactions
		(id, date, amount, merchant, plaid_name, provider_description, category, category_group, category_group_type,
		 notes, hide_from_reports, is_recurring, pending, review_status, needs_review, goal_id, goal_name, account_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer func() { _ = insertTx.Close() }()
	deleteTags, err := tx.Prepare(`DELETE FROM transaction_tags WHERE transaction_id = ?`)
	if err != nil {
		return err
	}
	defer func() { _ = deleteTags.Close() }()
	insertTag, err := tx.Prepare(`INSERT OR REPLACE INTO transaction_tags (transaction_id, tag_id, name) VALUES (?, ?, ?)`)
	if err != nil {
		return err
	}
	defer func() { _ = insertTag.Close() }()
	deleteSplits, err := tx.Prepare(`DELETE FROM transaction_splits WHERE transaction_id = ?`)
	if err != nil {
		return err
	}
	defer func() { _ = deleteSplits.Close() }()
	insertSplit, err := tx.Prepare(`INSERT OR REPLACE INTO transaction_splits (id, transaction_id, amount, category, merchant, notes) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer func() { _ = insertSplit.Close() }()
	for i := range txs {
		t := &txs[i]
		if _, err := insertTx.Exec(t.ID, t.Date.UTC().Format(time.RFC3339), t.Amount, t.Merchant, t.PlaidName,
			t.ProviderDescription, t.Category, t.CategoryGroup, t.CategoryGroupType, t.Notes,
			boolToInt(t.HideFromReports), boolToInt(t.IsRecurring), boolToInt(t.Pending), t.ReviewStatus,
			boolToInt(t.NeedsReview), t.GoalID, t.GoalName, t.AccountID); err != nil {
			return err
		}
		if _, err := deleteTags.Exec(t.ID); err != nil {
			return err
		}
		for _, tag := range t.Tags {
			if _, err := insertTag.Exec(t.ID, tag.ID, tag.Name); err != nil {
				return err
			}
		}
		if _, err := deleteSplits.Exec(t.ID); err != nil {
			return err
		}
		for _, split := range t.Splits {
			if _, err := insertSplit.Exec(split.ID, t.ID, split.Amount, split.Category, split.Merchant, split.Notes); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) SaveHoldings(holdings []Holding) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM holdings`); err != nil {
		return err
	}
	insertStmt, err := tx.Prepare(`INSERT OR REPLACE INTO holdings (id, ticker, name, quantity, basis, value, account_id) VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer func() { _ = insertStmt.Close() }()
	for i := range holdings {
		h := &holdings[i]
		if _, err := insertStmt.Exec(h.ID, h.Ticker, h.Name, h.Quantity, h.Basis, h.Value, h.AccountID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (s *Store) RecordSync(accountCount, txCount int) error {
	_, err := s.db.Exec(
		`INSERT INTO sync_meta (synced_at, accounts, tx_count) VALUES (?, ?, ?)`,
		time.Now().UTC().Format(time.RFC3339), accountCount, txCount,
	)
	return err
}

func (s *Store) LastSync() (*SyncMeta, error) {
	row := s.db.QueryRow(`SELECT id, synced_at, accounts, tx_count FROM sync_meta ORDER BY synced_at DESC, id DESC LIMIT 1`)
	var (
		id       uint
		syncedAt string
		accounts int
		txCount  int
	)
	if err := row.Scan(&id, &syncedAt, &accounts, &txCount); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	parsed, err := time.Parse(time.RFC3339, syncedAt)
	if err != nil {
		return nil, err
	}
	return &SyncMeta{ID: id, SyncedAt: parsed, Accounts: accounts, TxCount: txCount}, nil
}

func (s *Store) Accounts() ([]Account, error) {
	rows, err := s.db.Query(
		`SELECT id, display_name, account_type, type_group, display_balance, current_balance, is_manual, is_hidden, is_closed, updated_at
		 FROM accounts ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var accounts []Account
	for rows.Next() {
		var (
			a         Account
			updatedAt string
		)
		if err := rows.Scan(&a.ID, &a.DisplayName, &a.AccountType, &a.TypeGroup, &a.DisplayBalance, &a.CurrentBalance,
			&a.IsManual, &a.IsHidden, &a.IsClosed, &updatedAt); err != nil {
			return nil, err
		}
		parsed, err := time.Parse(time.RFC3339, updatedAt)
		if err != nil {
			return nil, err
		}
		a.UpdatedAt = parsed
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (s *Store) Transactions() ([]Transaction, error) {
	rows, err := s.db.Query(
		`SELECT id, date, amount, merchant, plaid_name, provider_description, category, category_group, category_group_type,
		        notes, COALESCE(hide_from_reports, 0), COALESCE(is_recurring, 0), pending, review_status, needs_review, goal_id, goal_name, account_id
		 FROM transactions ORDER BY date ASC, id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	txs, err := scanTransactions(rows)
	if err != nil {
		return nil, err
	}
	return txs, s.attachRelations(txs, false)
}

func scanTransactions(rows *sql.Rows) ([]Transaction, error) {
	var txs []Transaction
	for rows.Next() {
		var (
			t           Transaction
			date        string
			pending     int
			needsReview int
			hideReports int
			recurring   int
		)
		if err := rows.Scan(&t.ID, &date, &t.Amount, &t.Merchant, &t.PlaidName, &t.ProviderDescription, &t.Category,
			&t.CategoryGroup, &t.CategoryGroupType, &t.Notes, &hideReports, &recurring, &pending, &t.ReviewStatus,
			&needsReview, &t.GoalID, &t.GoalName, &t.AccountID); err != nil {
			return nil, err
		}
		parsed, err := time.Parse(time.RFC3339, date)
		if err != nil {
			return nil, err
		}
		t.Date = parsed
		t.Pending = pending == 1
		t.HideFromReports = hideReports == 1
		t.IsRecurring = recurring == 1
		t.NeedsReview = needsReview == 1
		txs = append(txs, t)
	}
	return txs, rows.Err()
}

const maxScopedRelationResults = 500

func (s *Store) attachRelations(txs []Transaction, scoped bool) error {
	if len(txs) == 0 {
		return nil
	}
	byID := make(map[string]int, len(txs))
	for i := range txs {
		byID[txs[i].ID] = i
	}
	where, args := transactionRelationScope(txs, scoped)

	tagRows, err := s.db.Query(`SELECT transaction_id, tag_id, name FROM transaction_tags`+where+` ORDER BY transaction_id, name`, args...)
	if err != nil {
		return err
	}
	defer func() { _ = tagRows.Close() }()
	for tagRows.Next() {
		var txID, tagID, name string
		if err := tagRows.Scan(&txID, &tagID, &name); err != nil {
			return err
		}
		if i, ok := byID[txID]; ok {
			txs[i].Tags = append(txs[i].Tags, Tag{ID: tagID, Name: name})
		}
	}
	if err := tagRows.Err(); err != nil {
		return err
	}

	splitRows, err := s.db.Query(`SELECT id, transaction_id, amount, category, merchant, notes FROM transaction_splits`+where+` ORDER BY transaction_id, id`, args...)
	if err != nil {
		return err
	}
	defer func() { _ = splitRows.Close() }()
	for splitRows.Next() {
		var (
			sp   Split
			txID string
		)
		if err := splitRows.Scan(&sp.ID, &txID, &sp.Amount, &sp.Category, &sp.Merchant, &sp.Notes); err != nil {
			return err
		}
		if i, ok := byID[txID]; ok {
			txs[i].Splits = append(txs[i].Splits, sp)
		}
	}
	return splitRows.Err()
}

func transactionRelationScope(txs []Transaction, scoped bool) (where string, args []any) {
	if !scoped || len(txs) > maxScopedRelationResults {
		return "", nil
	}
	placeholders := make([]string, len(txs))
	args = make([]any, len(txs))
	for i := range txs {
		placeholders[i] = "?"
		args[i] = txs[i].ID
	}
	return " WHERE transaction_id IN (" + strings.Join(placeholders, ",") + ")", args
}

func (s *Store) Holdings() ([]Holding, error) {
	rows, err := s.db.Query(`SELECT id, ticker, name, quantity, basis, value, account_id FROM holdings ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var holdings []Holding
	for rows.Next() {
		var h Holding
		if err := rows.Scan(&h.ID, &h.Ticker, &h.Name, &h.Quantity, &h.Basis, &h.Value, &h.AccountID); err != nil {
			return nil, err
		}
		holdings = append(holdings, h)
	}
	return holdings, rows.Err()
}

func (s *Store) SearchTransactions(query string) ([]Transaction, error) {
	like := "%" + query + "%"
	rows, err := s.db.Query(
		`SELECT id, date, amount, merchant, plaid_name, provider_description, category, category_group, category_group_type,
		        notes, COALESCE(hide_from_reports, 0), COALESCE(is_recurring, 0), pending, review_status, needs_review, goal_id, goal_name, account_id
		 FROM transactions
		 WHERE merchant LIKE ? OR notes LIKE ? OR category LIKE ? OR plaid_name LIKE ? OR provider_description LIKE ?
		    OR EXISTS (SELECT 1 FROM transaction_tags tt WHERE tt.transaction_id = transactions.id AND tt.name LIKE ?)
		 ORDER BY date DESC, id ASC`,
		like, like, like, like, like, like,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	txs, err := scanTransactions(rows)
	if err != nil {
		return nil, err
	}
	return txs, s.attachRelations(txs, true)
}

func (s *Store) Cleanup(before string) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	const deleteTags = `DELETE FROM transaction_tags WHERE transaction_id IN (SELECT id FROM transactions WHERE date < ?)`
	const deleteSplits = `DELETE FROM transaction_splits WHERE transaction_id IN (SELECT id FROM transactions WHERE date < ?)`
	if _, err := tx.Exec(deleteTags, before); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(deleteSplits, before); err != nil {
		return 0, err
	}
	result, err := tx.Exec(`DELETE FROM transactions WHERE date < ?`, before)
	if err != nil {
		return 0, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	return affected, tx.Commit()
}

func (s *Store) GetStats() (map[string]any, error) {
	var accCount, txCount, holdingCount int64
	if err := s.db.QueryRow(`SELECT
		(SELECT COUNT(*) FROM accounts),
		(SELECT COUNT(*) FROM transactions),
		(SELECT COUNT(*) FROM holdings)`).Scan(&accCount, &txCount, &holdingCount); err != nil {
		return nil, err
	}

	stats := map[string]any{
		"accounts":     accCount,
		"transactions": txCount,
		"holdings":     holdingCount,
	}

	lastSync, err := s.LastSync()
	if err != nil {
		return nil, err
	}
	if lastSync != nil {
		stats["last_synced_at"] = lastSync.SyncedAt.Format(time.RFC3339)
	}

	return stats, nil
}
