package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
)

// OpenDB abre la base de datos SQLite y aplica las migraciones.
func OpenDB(dbPath, migrationsDir string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir base de datos: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping base de datos: %w", err)
	}
	if err := Migrate(db, migrationsDir); err != nil {
		return nil, fmt.Errorf("migrar base de datos: %w", err)
	}
	return db, nil
}

// Migrate aplica todos los archivos .up.sql del directorio de migraciones en orden,
// registrando cada una en la tabla schema_migrations para evitar re-ejecuciones.
//
// Usa una única conexión y desactiva foreign_keys durante el loop: las
// migraciones de rebuild (DROP TABLE + RENAME) con hijos existentes fallan en
// SQLite si las FKs están activas al hacer COMMIT (SPEC-167). El estado se
// restaura antes de devolver la conexión al pool.
func Migrate(db *sql.DB, migrationsDir string) error {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("abrir conexión de migraciones: %w", err)
	}
	defer conn.Close()

	if err := ensureSchemaMigrationsTable(conn); err != nil {
		return fmt.Errorf("crear tabla de migraciones: %w", err)
	}

	var foreignKeys int
	if err := conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		return fmt.Errorf("leer pragma foreign_keys: %w", err)
	}
	if foreignKeys != 0 {
		if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys=OFF"); err != nil {
			return fmt.Errorf("desactivar foreign_keys para migrar: %w", err)
		}
		defer func() {
			_, _ = conn.ExecContext(context.Background(), "PRAGMA foreign_keys=ON")
		}()
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("leer migraciones: %w", err)
	}

	var ups []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".up.sql") {
			ups = append(ups, e.Name())
		}
	}
	sort.Strings(ups)

	for _, name := range ups {
		applied, err := isMigrationApplied(conn, name)
		if err != nil {
			return fmt.Errorf("verificar migración %s: %w", name, err)
		}
		if applied {
			continue
		}

		data, err := os.ReadFile(filepath.Join(migrationsDir, name))
		if err != nil {
			return fmt.Errorf("leer migración %s: %w", name, err)
		}

		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("iniciar transacción para %s: %w", name, err)
		}

		if _, err := tx.Exec(string(data)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("ejecutar migración %s: %w", name, err)
		}

		if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", name); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("registrar migración %s: %w", name, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("confirmar migración %s: %w", name, err)
		}
	}
	return nil
}

type sqlExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func ensureSchemaMigrationsTable(exec sqlExecutor) error {
	_, err := exec.ExecContext(context.Background(), `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	return err
}

func isMigrationApplied(exec sqlExecutor, version string) (bool, error) {
	var count int
	if err := exec.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}
