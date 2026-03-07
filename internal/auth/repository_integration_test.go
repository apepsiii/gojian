//go:build integration

package auth_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"cbt_apep/internal/auth"
	"cbt_apep/internal/testdb"
)

func TestMain(m *testing.M) {
	testdb.InitOnce()
	os.Exit(m.Run())
}

// ── helpers ───────────────────────────────────────────────────────────────────

// insertUser menyisipkan baris ke tabel users dan mengembalikan ID-nya.
func insertUser(t *testing.T, username, displayName, role string) int64 {
	t.Helper()
	db := testdb.GetRaw(t)
	suffix := fmt.Sprintf("-%d", time.Now().UnixNano())
	if username == "" {
		username = "user" + suffix
	}
	return testdb.LastInsertID(t, db,
		`INSERT INTO users (username, password_hash, display_name, role, is_active)
		 VALUES (?, '$2a$10$placeholder', ?, ?, 1)`,
		username, displayName, role,
	)
}

// cleanupUsers menghapus baris users yang di-insert test (by prefix username).
func cleanupUsers(t *testing.T, userIDs ...int64) {
	t.Helper()
	db := testdb.GetRaw(t)
	for _, id := range userIDs {
		testdb.MustExec(t, db, `DELETE FROM users WHERE id = ?`, id)
	}
}

// ── tests ─────────────────────────────────────────────────────────────────────

func TestAuthRepository_FindByUsername_Found(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	username := "integ_auth_" + suffix
	displayName := "Integration User"

	userID := insertUser(t, username, displayName, "teacher")
	t.Cleanup(func() { cleanupUsers(t, userID) })

	repo := auth.NewUserRepository(client)
	user, err := repo.FindByUsername(ctx, username)
	if err != nil {
		t.Fatalf("FindByUsername: %v", err)
	}

	if user.ID != userID {
		t.Errorf("user.ID = %d; want %d", user.ID, userID)
	}
	if user.Username != username {
		t.Errorf("user.Username = %q; want %q", user.Username, username)
	}
	if user.DisplayName != displayName {
		t.Errorf("user.DisplayName = %q; want %q", user.DisplayName, displayName)
	}
	if user.Role != "teacher" {
		t.Errorf("user.Role = %q; want %q", user.Role, "teacher")
	}
	if !user.IsActive {
		t.Error("user.IsActive = false; want true")
	}
}

func TestAuthRepository_FindByUsername_NotFound(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()

	repo := auth.NewUserRepository(client)
	_, err := repo.FindByUsername(ctx, "tidak_ada_sama_sekali_xyz_123")
	if err == nil {
		t.Fatal("ingin error ErrUserNotFound, dapat nil")
	}
	if err != auth.ErrUserNotFound {
		t.Errorf("error = %v; want ErrUserNotFound", err)
	}
}

func TestAuthRepository_FindByID_Found(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	username := "integ_byid_" + suffix

	userID := insertUser(t, username, "By ID User", "admin")
	t.Cleanup(func() { cleanupUsers(t, userID) })

	repo := auth.NewUserRepository(client)
	user, err := repo.FindByID(ctx, userID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}

	if user.ID != userID {
		t.Errorf("user.ID = %d; want %d", user.ID, userID)
	}
	if user.Username != username {
		t.Errorf("user.Username = %q; want %q", user.Username, username)
	}
}

func TestAuthRepository_FindByID_NotFound(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()

	repo := auth.NewUserRepository(client)
	_, err := repo.FindByID(ctx, 999999999)
	if err == nil {
		t.Fatal("ingin error ErrUserNotFound, dapat nil")
	}
	if err != auth.ErrUserNotFound {
		t.Errorf("error = %v; want ErrUserNotFound", err)
	}
}

func TestAuthRepository_FindByUsername_InactiveUser_StillReturned(t *testing.T) {
	// Verifikasi: repo mengembalikan user meskipun is_active = 0.
	// Logika aktif/tidak-aktif ada di service layer, bukan repository.
	client := testdb.GetClient(t)
	ctx := context.Background()
	db := testdb.GetRaw(t)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	username := "integ_inactive_" + suffix

	userID := testdb.LastInsertID(t, db,
		`INSERT INTO users (username, password_hash, display_name, role, is_active)
		 VALUES (?, '$2a$10$placeholder', 'Inactive User', 'teacher', 0)`,
		username,
	)
	t.Cleanup(func() { cleanupUsers(t, userID) })

	repo := auth.NewUserRepository(client)
	user, err := repo.FindByUsername(ctx, username)
	if err != nil {
		t.Fatalf("FindByUsername untuk user inactive: %v", err)
	}
	if user.IsActive {
		t.Error("user.IsActive = true; want false")
	}
}
