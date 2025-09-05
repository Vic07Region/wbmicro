package migrate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Migrator struct {
	db  *pgxpool.Pool
	dir string
}

func NewMigrator(db *pgxpool.Pool, dir string) *Migrator {
	return &Migrator{db: db, dir: dir}
}

func (m *Migrator) ensureTable(ctx context.Context) error {
	_, err := m.db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMP NOT NULL DEFAULT now()
		)`)
	return err
}

func (m *Migrator) appliedVersions(ctx context.Context) ([]string, error) {
	rows, err := m.db.Query(ctx, `SELECT version FROM schema_migrations ORDER BY applied_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var applied []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied = append(applied, v)
	}
	return applied, nil
}

func (m *Migrator) Up(ctx context.Context) error {
	if err := m.ensureTable(ctx); err != nil {
		return err
	}

	applied, err := m.appliedVersions(ctx)
	if err != nil {
		return err
	}
	appliedMap := make(map[string]bool)
	for _, v := range applied {
		appliedMap[v] = true
	}

	files, err := filepath.Glob(filepath.Join(m.dir, "*.up.sql"))
	if err != nil {
		return err
	}
	sort.Strings(files)

	for _, file := range files {
		version := strings.TrimSuffix(filepath.Base(file), ".up.sql")
		if appliedMap[version] {
			continue
		}

		sqlBytes, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err := m.db.Exec(ctx, string(sqlBytes)); err != nil {
			return err
		}
		if _, err := m.db.Exec(ctx, `INSERT INTO schema_migrations (version, applied_at) VALUES ($1, $2)`,
			version, time.Now()); err != nil {
			return err
		}
		fmt.Printf("Applied migration %s\n", version)
	}
	return nil
}

func (m *Migrator) Down(ctx context.Context) error {
	if err := m.ensureTable(ctx); err != nil {
		return err
	}

	applied, err := m.appliedVersions(ctx)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		fmt.Println("No migrations to roll back.")
		return nil
	}

	last := applied[len(applied)-1]
	file := filepath.Join(m.dir, last+".down.sql")

	sqlBytes, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read down migration %s: %w", last, err)
	}

	if _, err := m.db.Exec(ctx, string(sqlBytes)); err != nil {
		return err
	}
	if _, err := m.db.Exec(ctx, `DELETE FROM schema_migrations WHERE version=$1`, last); err != nil {
		return err
	}
	fmt.Printf("Rolled back migration %s\n", last)
	return nil
}
