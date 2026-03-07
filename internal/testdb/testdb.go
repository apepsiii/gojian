//go:build integration

// Package testdb menyediakan helper untuk integration test yang membutuhkan
// koneksi MySQL nyata.
//
// Cara pakai:
//
//	func TestMain(m *testing.M) {
//	    testdb.InitOnce()
//	    os.Exit(m.Run())
//	}
//
//	func TestSomething(t *testing.T) {
//	    db := testdb.GetRaw(t)
//	    client := testdb.GetClient(t)
//	    defer testdb.Cleanup(t, db, "table1", "table2")
//	    // ...
//	}
//
// Environment variables yang dibutuhkan (semua opsional, ada default):
//
//	TEST_DB_HOST     default: 127.0.0.1
//	TEST_DB_PORT     default: 3306
//	TEST_DB_USER     default: root
//	TEST_DB_PASSWORD default: ""
//	TEST_DB_NAME     default: cbt_test
package testdb

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	dbpkg "cbt_apep/internal/db"
	"cbt_apep/internal/config"
	"cbt_apep/internal/logger"

	_ "github.com/go-sql-driver/mysql"
)

var (
	once      sync.Once
	globalDB  *sql.DB
	globalCli *dbpkg.Client
	initErr   error
)

func testDBConfig() config.DBConfig {
	port := 3306
	if raw := os.Getenv("TEST_DB_PORT"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			port = n
		}
	}
	return config.DBConfig{
		Host:            getEnv("TEST_DB_HOST", "127.0.0.1"),
		Port:            port,
		User:            getEnv("TEST_DB_USER", "root"),
		Password:        getEnv("TEST_DB_PASSWORD", ""),
		Name:            getEnv("TEST_DB_NAME", "cbt_test"),
		MaxOpenConns:    5,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
		PingOnStartup:   true,
	}
}

// InitOnce membuka koneksi ke test DB sekali. Panggil dari TestMain.
// Jika koneksi gagal, test yang memanggil Get*() akan di-skip otomatis.
func InitOnce() {
	once.Do(func() {
		dbCfg := testDBConfig()
		cfg := &config.Config{DB: dbCfg}
		log := logger.New("testdb", "test")

		cli, err := dbpkg.New(cfg, log)
		if err != nil {
			initErr = fmt.Errorf("init test db client: %w", err)
			return
		}
		if !cli.Enabled() {
			initErr = fmt.Errorf("test db tidak tersedia (host/user/name kosong atau ping gagal)")
			return
		}
		globalCli = cli
		globalDB = cli.SQL()
	})
}

// GetRaw mengembalikan *sql.DB test. Jika tidak tersedia, test di-skip.
func GetRaw(t *testing.T) *sql.DB {
	t.Helper()
	if initErr != nil {
		t.Skipf("integration test DB tidak tersedia: %v", initErr)
	}
	if globalDB == nil {
		t.Skip("integration test DB belum diinisialisasi — panggil testdb.InitOnce() di TestMain")
	}
	return globalDB
}

// GetClient mengembalikan *db.Client test. Jika tidak tersedia, test di-skip.
func GetClient(t *testing.T) *dbpkg.Client {
	t.Helper()
	_ = GetRaw(t) // trigger skip jika belum siap
	return globalCli
}

// Cleanup menghapus semua baris dari tabel-tabel yang diberikan menggunakan
// DELETE (bukan TRUNCATE) agar tidak ada masalah hak akses. Urutan tabel
// penting — letakkan tabel dengan FK paling dalam lebih dulu.
func Cleanup(t *testing.T, db *sql.DB, tables ...string) {
	t.Helper()
	ctx := context.Background()
	for _, tbl := range tables {
		if !isValidTableName(tbl) {
			t.Errorf("cleanup: nama tabel tidak valid: %q", tbl)
			continue
		}
		if _, err := db.ExecContext(ctx, "DELETE FROM "+tbl); err != nil {
			t.Errorf("cleanup table %q: %v", tbl, err)
		}
	}
}

// MustExec menjalankan SQL dan menggagalkan test jika terjadi error.
func MustExec(t *testing.T, db *sql.DB, query string, args ...interface{}) sql.Result {
	t.Helper()
	res, err := db.ExecContext(context.Background(), query, args...)
	if err != nil {
		t.Fatalf("MustExec: %v\nquery: %s", err, query)
	}
	return res
}

// MustExecMulti menjalankan beberapa pernyataan SQL yang dipisah titik koma.
// Berguna untuk seed awal dalam test.
func MustExecMulti(t *testing.T, db *sql.DB, stmts string) {
	t.Helper()
	for _, stmt := range strings.Split(stmts, ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.ExecContext(context.Background(), stmt); err != nil {
			t.Fatalf("MustExecMulti: %v\nstmt: %s", err, stmt)
		}
	}
}

// LastInsertID menjalankan INSERT dan mengembalikan ID baris terakhir.
func LastInsertID(t *testing.T, db *sql.DB, query string, args ...interface{}) int64 {
	t.Helper()
	res := MustExec(t, db, query, args...)
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertID: %v", err)
	}
	return id
}

// ── helpers ──────────────────────────────────────────────────────────────────

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func isValidTableName(name string) bool {
	for _, ch := range name {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
			return false
		}
	}
	return len(name) > 0
}
