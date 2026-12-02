package db

import "testing"

// TestMigrate071TransactionsDocumentRef verifica la columna document_ref, su
// índice parcial no único y el down reversible (SPEC-176).
func TestMigrate071TransactionsDocumentRef(t *testing.T) {
	database := openMigrateTest(t, "mig071")
	database.SetMaxOpenConns(1)

	assertTableColumns(t, database, "transactions", []string{
		"id", "account_id", "category_id", "currency_id", "date", "payee", "memo",
		"document_ref", "outflow", "inflow", "cleared", "source_bill_id",
		"deleted_at", "created_at", "updated_at",
	})

	var indexSQL string
	if err := database.QueryRow(
		`SELECT sql FROM sqlite_master WHERE type='index' AND name='idx_transactions_document_ref'`,
	).Scan(&indexSQL); err != nil {
		t.Fatalf("índice idx_transactions_document_ref: %v", err)
	}
	if indexSQL == "" {
		t.Fatal("el índice debería existir")
	}

	if _, err := database.Exec(`INSERT INTO accounts (name, type, currency_id, starting_balance) VALUES ('Cuenta Demo', 'checking', 1, 0)`); err != nil {
		t.Fatalf("insertar cuenta: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO transactions (account_id, currency_id, date, payee, document_ref, outflow)
		VALUES (1, 1, '2026-03-10', 'Proveedor Demo', 'F000000000000001', 1200)
	`); err != nil {
		t.Fatalf("insertar transacción con referencia: %v", err)
	}
	var stored string
	if err := database.QueryRow(
		`SELECT document_ref FROM transactions WHERE payee = 'Proveedor Demo'`,
	).Scan(&stored); err != nil {
		t.Fatalf("leer document_ref: %v", err)
	}
	if stored != "F000000000000001" {
		t.Fatalf("document_ref = %q", stored)
	}

	// La referencia vacía se persiste como '' y no entra en el índice.
	if _, err := database.Exec(`
		INSERT INTO transactions (account_id, currency_id, date, payee, outflow)
		VALUES (1, 1, '2026-03-11', 'Sin Documento', 10)
	`); err != nil {
		t.Fatalf("insertar transacción sin referencia: %v", err)
	}
	var emptyCount int
	if err := database.QueryRow(
		`SELECT COUNT(*) FROM transactions WHERE document_ref = ''`,
	).Scan(&emptyCount); err != nil {
		t.Fatalf("contar referencias vacías: %v", err)
	}
	if emptyCount != 1 {
		t.Fatalf("referencias vacías = %d, quiero 1", emptyCount)
	}

	down, err := readMigrationFile(t, "0071_transactions_document_ref.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("ejecutar down: %v", err)
	}
	var columnCount int
	if err := database.QueryRow(
		`SELECT COUNT(*) FROM pragma_table_info('transactions') WHERE name = 'document_ref'`,
	).Scan(&columnCount); err != nil {
		t.Fatalf("verificar down: %v", err)
	}
	if columnCount != 0 {
		t.Fatal("document_ref debería desaparecer tras el down")
	}
}
