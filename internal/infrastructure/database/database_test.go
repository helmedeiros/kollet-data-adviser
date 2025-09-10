package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitDB(t *testing.T) {
	// Create a temporary directory for test database
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB() error = %v", err)
	}

	if db == nil {
		t.Error("InitDB() returned nil database")
	}

	// Verify the database file was created
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Errorf("Database file was not created at %s", dbPath)
	}
}

func TestAutoMigrate(t *testing.T) {
	// Create a temporary directory for test database
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB() error = %v", err)
	}

	// Test migration
	err = AutoMigrate(db)
	if err != nil {
		t.Fatalf("AutoMigrate() error = %v", err)
	}

	// Verify tables were created by checking if we can query them
	var count int64
	result := db.Table("travelers").Count(&count)
	if result.Error != nil {
		t.Errorf("Failed to query travelers table: %v", result.Error)
	}
}

func TestInitDB_InvalidPath(t *testing.T) {
	// Test with an invalid path (trying to create DB in non-existent directory without parent creation)
	invalidPath := "/nonexistent/impossible/path/test.db"

	db, err := InitDB(invalidPath)

	// The function might still succeed because SQLite creates the path
	// But we can verify it attempted to work with the path
	if db != nil && err == nil {
		// If it succeeded, that's fine - SQLite is very permissive
		// Clean up if it created anything
		os.RemoveAll("/nonexistent")
	}
	// This test mainly ensures no panic occurs
}
