package materials

import (
	"context"
	"database/sql"
	"errors"

	"cbt_apep/internal/db"
	"cbt_apep/internal/repository"
)

var ErrMaterialNotFound = errors.New("material not found")

type Repository interface {
	List(ctx context.Context) ([]Material, error)
	ListBySubject(ctx context.Context, subjectID int64) ([]Material, error)
	Get(ctx context.Context, id int64) (*Material, error)
	Create(ctx context.Context, input CreateMaterialInput, createdBy int64) (*Material, error)
	Update(ctx context.Context, id int64, input UpdateMaterialInput) (*Material, error)
	Delete(ctx context.Context, id int64) error
}

type SQLRepository struct { base *repository.Base }

func NewRepository(client *db.Client) *SQLRepository { return &SQLRepository{base: repository.NewBase(client)} }

func (r *SQLRepository) List(ctx context.Context) ([]Material, error) {
	if r.base == nil || !r.base.Enabled() { return []Material{seedMaterial()}, nil }
	const query = `SELECT id, subject_id, title, content, attachment_id, created_by, created_at, updated_at FROM materials ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]Material, 0)
	for rows.Next() {
		item, err := scanMaterial(rows)
		if err != nil { return nil, err }
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) ListBySubject(ctx context.Context, subjectID int64) ([]Material, error) {
	if r.base == nil || !r.base.Enabled() {
		seed := seedMaterial()
		if subjectID > 0 && seed.SubjectID != subjectID { return []Material{}, nil }
		return []Material{seed}, nil
	}
	const query = `SELECT id, subject_id, title, content, attachment_id, created_by, created_at, updated_at FROM materials WHERE subject_id = ? ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query, subjectID)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]Material, 0)
	for rows.Next() {
		item, err := scanMaterial(rows)
		if err != nil { return nil, err }
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) Get(ctx context.Context, id int64) (*Material, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedMaterial()
		if item.ID != id { return nil, ErrMaterialNotFound }
		return &item, nil
	}
	const query = `SELECT id, subject_id, title, content, attachment_id, created_by, created_at, updated_at FROM materials WHERE id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, query, id)
	return scanMaterial(row)
}

func (r *SQLRepository) Create(ctx context.Context, input CreateMaterialInput, createdBy int64) (*Material, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedMaterial()
		item.ID = 2
		hydrateMaterial(&item, input)
		item.CreatedBy = createdBy
		return &item, nil
	}
	const query = `INSERT INTO materials (subject_id, title, content, attachment_id, created_by) VALUES (?, ?, ?, ?, ?)`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.SubjectID, input.Title, nullableString(input.Content), nullableInt64(input.AttachmentID), createdBy)
	if err != nil { return nil, err }
	id, err := result.LastInsertId()
	if err != nil { return nil, err }
	return r.Get(ctx, id)
}

func (r *SQLRepository) Update(ctx context.Context, id int64, input UpdateMaterialInput) (*Material, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedMaterial()
		item.ID = id
		hydrateMaterial(&item, input)
		return &item, nil
	}
	const query = `UPDATE materials SET subject_id = ?, title = ?, content = ?, attachment_id = ? WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.SubjectID, input.Title, nullableString(input.Content), nullableInt64(input.AttachmentID), id)
	if err != nil { return nil, err }
	affected, err := result.RowsAffected()
	if err != nil { return nil, err }
	if affected == 0 { return nil, ErrMaterialNotFound }
	return r.Get(ctx, id)
}

func (r *SQLRepository) Delete(ctx context.Context, id int64) error {
	if r.base == nil || !r.base.Enabled() { return nil }
	const query = `DELETE FROM materials WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, id)
	if err != nil { return err }
	affected, err := result.RowsAffected()
	if err != nil { return err }
	if affected == 0 { return ErrMaterialNotFound }
	return nil
}

func scanMaterial(scanner interface{ Scan(dest ...interface{}) error }) (*Material, error) {
	var item Material
	var content sql.NullString
	var attachmentID sql.NullInt64
	if err := scanner.Scan(&item.ID, &item.SubjectID, &item.Title, &content, &attachmentID, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrMaterialNotFound }
		return nil, err
	}
	item.Content = content.String
	if attachmentID.Valid { item.AttachmentID = &attachmentID.Int64 }
	return &item, nil
}

func hydrateMaterial(item *Material, input CreateMaterialInput) {
	item.SubjectID = input.SubjectID
	item.Title = input.Title
	item.Content = input.Content
	item.AttachmentID = input.AttachmentID
}

func nullableString(value string) sql.NullString { if value == "" { return sql.NullString{} }; return sql.NullString{String: value, Valid: true} }
func nullableInt64(value *int64) sql.NullInt64 { if value == nil { return sql.NullInt64{} }; return sql.NullInt64{Int64: *value, Valid: true} }
func seedMaterial() Material { return Material{ID: 1, SubjectID: 1, Title: "Materi Persamaan Linear", Content: "Ringkasan materi awal", CreatedBy: 1} }