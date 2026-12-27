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
	// This also creates the database file before its permissions are locked down.
	if _, err := db.Exec(`PRAGMA journal_mode=WAL;
PRAGMA synchronous=NORMAL;
PRAGMA busy_timeout=5000`); err != nil {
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

func (s *Store) withTx(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) SaveAccounts(accounts []Account) error {
	if len(accounts) == 0 {
		return errEmptySlice
	}
	return s.withTx(func(tx *sql.Tx) error {
		args := make([]any, 0, len(accounts)*10)
		for i := range accounts {
			a := &accounts[i]
			args = append(args, a.ID, a.DisplayName, a.AccountType, a.TypeGroup, a.DisplayBalance, a.CurrentBalance,
				boolToInt(a.IsManual), boolToInt(a.IsHidden), boolToInt(a.IsClosed), a.UpdatedAt.UTC().Format(time.RFC3339))
		}
		return execBatchInsert(tx, `INSERT OR REPLACE INTO accounts
			(id, display_name, account_type, type_group, display_balance, current_balance, is_manual, is_hidden, is_closed, updated_at)`, 10, 500, args)
	})
}

func (s *Store) SaveTransactions(txs []Transaction) error {
	if len(txs) == 0 {
		return errEmptySlice
	}
	tagCount, splitCount := 0, 0
	for i := range txs {
		tagCount += len(txs[i].Tags)
		splitCount += len(txs[i].Splits)
	}
	return s.withTx(func(tx *sql.Tx) error {
		txArgs := make([]any, 0, len(txs)*18)
		ids := make([]string, len(txs))
		tagArgs := make([]any, 0, tagCount*3)
		splitArgs := make([]any, 0, splitCount*6)
		for i := range txs {
			t := &txs[i]
			ids[i] = t.ID
			txArgs = append(txArgs, t.ID, t.Date.UTC().Format(time.RFC3339), t.Amount, t.Merchant, t.PlaidName,
				t.ProviderDescription, t.Category, t.CategoryGroup, t.CategoryGroupType, t.Notes,
				boolToInt(t.HideFromReports), boolToInt(t.IsRecurring), boolToInt(t.Pending), t.ReviewStatus,
				boolToInt(t.NeedsReview), t.GoalID, t.GoalName, t.AccountID)
			for _, tag := range t.Tags {
				tagArgs = append(tagArgs, t.ID, tag.ID, tag.Name)
			}
			for _, split := range t.Splits {
				splitArgs = append(splitArgs, split.ID, t.ID, split.Amount, split.Category, split.Merchant, split.Notes)
			}
		}
		if err := execBatchInsert(tx, `INSERT OR REPLACE INTO transactions
			(id, date, amount, merchant, plaid_name, provider_description, category, category_group, category_group_type,
			 notes, hide_from_reports, is_recurring, pending, review_status, needs_review, goal_id, goal_name, account_id)`, 18, 500, txArgs); err != nil {
			return err
		}
		deleteArgs := make([]any, min(len(ids), 500))
		if err := execBatchDeleteByID(tx, `DELETE FROM transaction_tags WHERE transaction_id`, ids, 500, deleteArgs); err != nil {
			return err
		}
		if err := execBatchInsert(tx, `INSERT OR REPLACE INTO transaction_tags (transaction_id, tag_id, name)`, 3, 1000, tagArgs); err != nil {
			return err
		}
		if err := execBatchDeleteByID(tx, `DELETE FROM transaction_splits WHERE transaction_id`, ids, 500, deleteArgs); err != nil {
			return err
		}
		return execBatchInsert(tx, `INSERT OR REPLACE INTO transaction_splits (id, transaction_id, amount, category, merchant, notes)`, 6, 1000, splitArgs)
	})
}

func (s *Store) SaveHoldings(holdings []Holding) error {
	return s.withTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM holdings`); err != nil {
			return err
		}
		args := make([]any, 0, len(holdings)*7)
		for i := range holdings {
			h := &holdings[i]
			args = append(args, h.ID, h.Ticker, h.Name, h.Quantity, h.Basis, h.Value, h.AccountID)
		}
		return execBatchInsert(tx, `INSERT OR REPLACE INTO holdings (id, ticker, name, quantity, basis, value, account_id)`, 7, 1000, args)
	})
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
	parsed, err := parseRFC3339Fast(syncedAt)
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
		parsed, err := parseRFC3339Fast(updatedAt)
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

	txs, err := scanTransactions(rows, 1024)
	if err != nil {
		return nil, err
	}
	return txs, s.attachRelations(txs, false)
}

func scanTransactions(rows *sql.Rows, initialCap int) ([]Transaction, error) {
	txs := make([]Transaction, 0, initialCap)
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
		parsed, err := parseRFC3339Fast(date)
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
	lastTxID := ""
	lastIdx := -1
	seenTx := false
	for tagRows.Next() {
		var txID, tagID, name string
		if err := tagRows.Scan(&txID, &tagID, &name); err != nil {
			return err
		}
		if !seenTx || txID != lastTxID {
			seenTx = true
			lastTxID = txID
			lastIdx = -1
			if i, ok := byID[txID]; ok {
				lastIdx = i
			}
		}
		if lastIdx >= 0 {
			txs[lastIdx].Tags = append(txs[lastIdx].Tags, Tag{ID: tagID, Name: name})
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
	lastTxID = ""
	lastIdx = -1
	seenTx = false
	for splitRows.Next() {
		var (
			sp   Split
			txID string
		)
		if err := splitRows.Scan(&sp.ID, &txID, &sp.Amount, &sp.Category, &sp.Merchant, &sp.Notes); err != nil {
			return err
		}
		if !seenTx || txID != lastTxID {
			seenTx = true
			lastTxID = txID
			lastIdx = -1
			if i, ok := byID[txID]; ok {
				lastIdx = i
			}
		}
		if lastIdx >= 0 {
			txs[lastIdx].Splits = append(txs[lastIdx].Splits, sp)
		}
	}
	return splitRows.Err()
}

func transactionRelationScope(txs []Transaction, scoped bool) (where string, args []any) {
	if !scoped || len(txs) > maxScopedRelationResults {
		return "", nil
	}
	args = make([]any, len(txs))
	for i := range txs {
		args[i] = txs[i].ID
	}
	return " WHERE transaction_id IN (?" + strings.Repeat(",?", len(txs)-1) + ")", args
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
		    OR id IN (SELECT transaction_id FROM transaction_tags WHERE name LIKE ?)
		 ORDER BY date DESC, id ASC`,
		like, like, like, like, like, like,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	txs, err := scanTransactions(rows, 32)
	if err != nil {
		return nil, err
	}
	return txs, s.attachRelations(txs, true)
}

func (s *Store) Cleanup(before string) (int64, error) {
	var affected int64
	err := s.withTx(func(tx *sql.Tx) error {
		const deleteTags = `DELETE FROM transaction_tags WHERE transaction_id IN (SELECT id FROM transactions WHERE date < ?)`
		const deleteSplits = `DELETE FROM transaction_splits WHERE transaction_id IN (SELECT id FROM transactions WHERE date < ?)`
		if _, err := tx.Exec(deleteTags, before); err != nil {
			return err
		}
		if _, err := tx.Exec(deleteSplits, before); err != nil {
			return err
		}
		result, err := tx.Exec(`DELETE FROM transactions WHERE date < ?`, before)
		if err != nil {
			return err
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		affected = rowsAffected
		return nil
	})
	return affected, err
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
