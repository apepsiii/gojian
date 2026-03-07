package masterdata

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cbt_apep/internal/db"
	"cbt_apep/internal/repository"
)

var ErrNotFound = errors.New("reference item not found")

// ErrInvalidTable is returned when an unsupported table name is passed to a
// repository method. This prevents fmt.Sprintf-based SQL from being called
// with arbitrary attacker-controlled strings.
var ErrInvalidTable = errors.New("invalid or unsupported reference table")

// allowedTables is the closed set of table names that masterdata repository
// methods may operate on. Any value not in this map is rejected before it
// reaches a fmt.Sprintf call.
var allowedTables = map[string]bool{
	"classes":      true,
	"levels":       true,
	"departments":  true,
	"subjects":     true,
	"exam_types":   true,
	"exam_sessions": true,
}

func validateTable(table string) error {
	if !allowedTables[table] {
		return ErrInvalidTable
	}
	return nil
}

type Repository interface {
	List(ctx context.Context, table string) ([]ReferenceItem, error)
	Get(ctx context.Context, table string, id int64) (*ReferenceItem, error)
	Create(ctx context.Context, table string, input ReferenceInput) (*ReferenceItem, error)
	Update(ctx context.Context, table string, id int64, input ReferenceInput) (*ReferenceItem, error)
	Delete(ctx context.Context, table string, id int64) error
}

type SQLRepository struct {
	base *repository.Base
}

func NewRepository(client *db.Client) *SQLRepository {
	return &SQLRepository{base: repository.NewBase(client)}
}

func (r *SQLRepository) List(ctx context.Context, table string) ([]ReferenceItem, error) {
	if err := validateTable(table); err != nil {
		return nil, err
	}
	if r.base == nil || !r.base.Enabled() {
		return seedReferenceItems(table), nil
	}

	query := selectQuery(table) + " ORDER BY id ASC"
	rows, err := r.base.Executor(nil).QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ReferenceItem, 0)
	for rows.Next() {
		item, err := scanReference(rows, table)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) Get(ctx context.Context, table string, id int64) (*ReferenceItem, error) {
	if err := validateTable(table); err != nil {
		return nil, err
	}
	if r.base == nil || !r.base.Enabled() {
		for _, item := range seedReferenceItems(table) {
			if item.ID == id {
				copyItem := item
				return &copyItem, nil
			}
		}
		return nil, ErrNotFound
	}

	query := selectQuery(table) + " WHERE id = ? LIMIT 1"
	row := r.base.Executor(nil).QueryRowContext(ctx, query, id)
	return scanReferenceRow(row, table)
}

func (r *SQLRepository) Create(ctx context.Context, table string, input ReferenceInput) (*ReferenceItem, error) {
	if err := validateTable(table); err != nil {
		return nil, err
	}
	if r.base == nil || !r.base.Enabled() {
		items := seedReferenceItems(table)
		item := seedReferenceItem(table, int64(len(items)+1), input)
		return &item, nil
	}

	query, args := insertQuery(table, input)
	result, err := r.base.Executor(nil).ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, table, id)
}

func (r *SQLRepository) Update(ctx context.Context, table string, id int64, input ReferenceInput) (*ReferenceItem, error) {
	if err := validateTable(table); err != nil {
		return nil, err
	}
	if r.base == nil || !r.base.Enabled() {
		item := seedReferenceItem(table, id, input)
		return &item, nil
	}

	query, args := updateQuery(table, id, input)
	result, err := r.base.Executor(nil).ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return r.Get(ctx, table, id)
}

func (r *SQLRepository) Delete(ctx context.Context, table string, id int64) error {
	if err := validateTable(table); err != nil {
		return err
	}
	if r.base == nil || !r.base.Enabled() {
		return nil
	}

	query := fmt.Sprintf("DELETE FROM %s WHERE id = ?", table)
	result, err := r.base.Executor(nil).ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func selectQuery(table string) string {
	switch table {
	case "departments", "subjects":
		return fmt.Sprintf("SELECT id, name, code, created_at, updated_at FROM %s", table)
	case "exam_sessions":
		return "SELECT id, name, start_time, end_time, created_at, updated_at FROM exam_sessions"
	default:
		return fmt.Sprintf("SELECT id, name, created_at, updated_at FROM %s", table)
	}
}

func insertQuery(table string, input ReferenceInput) (string, []interface{}) {
	switch table {
	case "departments", "subjects":
		return fmt.Sprintf("INSERT INTO %s (name, code) VALUES (?, ?)", table), []interface{}{input.Name, input.Code}
	case "exam_sessions":
		return "INSERT INTO exam_sessions (name, start_time, end_time) VALUES (?, ?, ?)", []interface{}{input.Name, nullableString(input.StartTime), nullableString(input.EndTime)}
	default:
		return fmt.Sprintf("INSERT INTO %s (name) VALUES (?)", table), []interface{}{input.Name}
	}
}

func updateQuery(table string, id int64, input ReferenceInput) (string, []interface{}) {
	switch table {
	case "departments", "subjects":
		return fmt.Sprintf("UPDATE %s SET name = ?, code = ? WHERE id = ?", table), []interface{}{input.Name, input.Code, id}
	case "exam_sessions":
		return "UPDATE exam_sessions SET name = ?, start_time = ?, end_time = ? WHERE id = ?", []interface{}{input.Name, nullableString(input.StartTime), nullableString(input.EndTime), id}
	default:
		return fmt.Sprintf("UPDATE %s SET name = ? WHERE id = ?", table), []interface{}{input.Name, id}
	}
}

func scanReference(rows *sql.Rows, table string) (*ReferenceItem, error) {
	item := &ReferenceItem{}
	switch table {
	case "departments", "subjects":
		if err := rows.Scan(&item.ID, &item.Name, &item.Code, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
	case "exam_sessions":
		var start, end sql.NullString
		if err := rows.Scan(&item.ID, &item.Name, &start, &end, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		if start.Valid {
			item.StartTime = start.String
		}
		if end.Valid {
			item.EndTime = end.String
		}
	default:
		if err := rows.Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
	}
	return item, nil
}

func scanReferenceRow(row *sql.Row, table string) (*ReferenceItem, error) {
	item := &ReferenceItem{}
	switch table {
	case "departments", "subjects":
		if err := row.Scan(&item.ID, &item.Name, &item.Code, &item.CreatedAt, &item.UpdatedAt); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, err
		}
	case "exam_sessions":
		var start, end sql.NullString
		if err := row.Scan(&item.ID, &item.Name, &start, &end, &item.CreatedAt, &item.UpdatedAt); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		if start.Valid {
			item.StartTime = start.String
		}
		if end.Valid {
			item.EndTime = end.String
		}
	default:
		if err := row.Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, err
		}
	}
	return item, nil
}

func nullableString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

func seedReferenceItems(table string) []ReferenceItem {
	switch table {
	case "classes":
		return []ReferenceItem{{ID: 1, Name: "X-A"}}
	case "levels":
		return []ReferenceItem{{ID: 1, Name: "X"}}
	case "departments":
		return []ReferenceItem{{ID: 1, Name: "Teknik Komputer dan Jaringan", Code: "TKJ"}}
	case "subjects":
		return []ReferenceItem{{ID: 1, Name: "Matematika", Code: "MAT"}}
	case "exam_types":
		return []ReferenceItem{{ID: 1, Name: "UTS"}}
	case "exam_sessions":
		return []ReferenceItem{{ID: 1, Name: "Sesi 1", StartTime: "07:00:00", EndTime: "09:00:00"}}
	default:
		return []ReferenceItem{}
	}
}

func seedReferenceItem(table string, id int64, input ReferenceInput) ReferenceItem {
	return ReferenceItem{ID: id, Name: input.Name, Code: input.Code, StartTime: input.StartTime, EndTime: input.EndTime}
}