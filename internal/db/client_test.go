package db

import (
	"database/sql"
	"testing"
)

func TestWithTransactionCallsCallbackWhenDatabaseDisabled(t *testing.T) {
	client := &Client{}
	called := false

	err := client.WithTransaction(t.Context(), func(tx *sql.Tx) error {
		called = true
		if tx != nil {
			t.Fatal("expected nil transaction when database is disabled")
		}
		return nil
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !called {
		t.Fatal("expected callback to be called")
	}
}