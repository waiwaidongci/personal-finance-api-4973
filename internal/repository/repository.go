package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"personal-finance-api/internal/model"
)

var ErrTransactionNotFound = errors.New("transaction not found")

type Repository struct {
	db *sql.DB
}

func Open(dbPath string) (*Repository, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite database: %w", err)
	}

	return &Repository{db: db}, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

func (r *Repository) Migrate(migrationsPath string) error {
	entries, err := os.ReadDir(migrationsPath)
	if err != nil {
		return fmt.Errorf("read migrations directory: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(migrationsPath, name))
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		if _, err := r.db.Exec(string(data)); err != nil {
			return fmt.Errorf("execute migration %s: %w", name, err)
		}
	}

	return nil
}

func (r *Repository) Create(ctx context.Context, txn model.Transaction) (model.Transaction, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	txn.CreatedAt = now
	txn.UpdatedAt = now

	result, err := r.db.ExecContext(
		ctx,
		`INSERT INTO transactions (type, amount, category, description, date, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		txn.Type, txn.Amount, txn.Category, txn.Description, txn.Date, txn.CreatedAt, txn.UpdatedAt,
	)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("insert transaction: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.Transaction{}, fmt.Errorf("read inserted transaction id: %w", err)
	}

	return r.GetByID(ctx, id)
}

func (r *Repository) List(ctx context.Context, filter model.ListFilter) ([]model.Transaction, int64, error) {
	where := []string{"1 = 1"}
	args := make([]any, 0, 2)

	if filter.Type != "" {
		where = append(where, "type = ?")
		args = append(args, filter.Type)
	}
	if filter.Month != "" {
		where = append(where, `strftime('%Y-%m', "date") = ?`)
		args = append(args, filter.Month)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions WHERE "+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count transactions: %w", err)
	}

	offset := (filter.Page - 1) * filter.PageSize
	query := `SELECT id, type, amount, category, description, date, created_at, updated_at
		FROM transactions WHERE ` + whereSQL + ` ORDER BY date DESC, id DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), filter.PageSize, offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query transactions: %w", err)
	}
	defer rows.Close()

	items := make([]model.Transaction, 0, int(total))
	for rows.Next() {
		var txn model.Transaction
		if err := rows.Scan(&txn.ID, &txn.Type, &txn.Amount, &txn.Category, &txn.Description, &txn.Date, &txn.CreatedAt, &txn.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan transaction: %w", err)
		}
		items = append(items, txn)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate transactions: %w", err)
	}

	return items, total, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (model.Transaction, error) {
	var txn model.Transaction
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, type, amount, category, description, date, created_at, updated_at
		 FROM transactions WHERE id = ?`,
		id,
	).Scan(&txn.ID, &txn.Type, &txn.Amount, &txn.Category, &txn.Description, &txn.Date, &txn.CreatedAt, &txn.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Transaction{}, ErrTransactionNotFound
	}
	if err != nil {
		return model.Transaction{}, fmt.Errorf("get transaction: %w", err)
	}
	return txn, nil
}

func (r *Repository) Update(ctx context.Context, txn model.Transaction) (model.Transaction, error) {
	txn.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE transactions
		 SET type = ?, amount = ?, category = ?, description = ?, date = ?, updated_at = ?
		 WHERE id = ?`,
		txn.Type, txn.Amount, txn.Category, txn.Description, txn.Date, txn.UpdatedAt, txn.ID,
	)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("update transaction: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return model.Transaction{}, fmt.Errorf("read updated transaction count: %w", err)
	}
	if affected == 0 {
		return model.Transaction{}, ErrTransactionNotFound
	}

	return r.GetByID(ctx, txn.ID)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM transactions WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deleted transaction count: %w", err)
	}
	if affected == 0 {
		return ErrTransactionNotFound
	}
	return nil
}

func (r *Repository) MonthlyTotals(ctx context.Context, month string) (income int64, expense int64, err error) {
	err = r.db.QueryRowContext(
		ctx,
		`SELECT
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount END), 0)
		 FROM transactions
		 WHERE strftime('%Y-%m', "date") = ?`,
		month,
	).Scan(&income, &expense)
	if err != nil {
		return 0, 0, fmt.Errorf("query monthly totals: %w", err)
	}
	return income, expense, nil
}
