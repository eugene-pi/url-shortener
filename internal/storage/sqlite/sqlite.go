package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/eugene-pi/url-shortener/internal/storage"
	_ "modernc.org/sqlite"
)

type Storage struct {
	db *sql.DB
}

func NewStorage(dbPath string) (*Storage, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	    // Создаем таблицу, если ее еще нет
    stmt, err := db.Prepare(`
    CREATE TABLE IF NOT EXISTS url(
        id INTEGER PRIMARY KEY,
        alias TEXT NOT NULL UNIQUE,
        url TEXT NOT NULL);
    CREATE INDEX IF NOT EXISTS idx_alias ON url(alias);
    `)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare statement: %w", err)
	}
	_, err = stmt.Exec()
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}
	if _, err := stmt.Exec(); err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}
	return &Storage{db: db}, nil
}

func (s *Storage) Close() error {
	return s.db.Close()
}

func (s *Storage) SaveURL(ctx context.Context, alias, url string) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO url (alias, url) VALUES (?, ?)", alias, url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("alias already exists: %v %w", err, storage.ErrAlreadyExists)
		}
		return fmt.Errorf("failed to save URL: %w", err)
	}
	return nil
}

func (s *Storage) GetURL(ctx context.Context, alias string) (string, error) {
	var url string
	err := s.db.QueryRowContext(ctx, "SELECT url FROM url WHERE alias = ?", alias).Scan(&url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("alias not found: %v %w", err, storage.ErrNotFound)
		}
		return "", fmt.Errorf("failed to get URL: %w", err)
	}
	return url, nil
}

func (s *Storage) DeleteURL(ctx context.Context, alias string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM url WHERE alias = ?", alias)
	if err != nil {
		return fmt.Errorf("failed to delete URL: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("alias not found: %w", storage.ErrNotFound)
	}
	return nil
}
