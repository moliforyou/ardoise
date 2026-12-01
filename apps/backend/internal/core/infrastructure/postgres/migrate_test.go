package postgres

import "testing"

func TestMigrations_DownThenUp(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	m, err := newMigrator(db)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Down(); err != nil {
		t.Fatalf("down: %v", err)
	}
	var tables int
	if err := db.QueryRow(`SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name <> 'schema_migrations'`).Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables != 0 {
		t.Errorf("down left %d tables behind", tables)
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("up after down: %v", err)
	}
}
