package students

import (
	"context"
	"database/sql"
	"errors"

	"cbt_apep/internal/db"
	"cbt_apep/internal/repository"
)

var ErrNotFound = errors.New("student not found")

type Repository interface {
	List(ctx context.Context) ([]Student, error)
	Get(ctx context.Context, id int64) (*Student, error)
	Create(ctx context.Context, input CreateStudentInput, passwordHash string) (*Student, error)
	Update(ctx context.Context, id int64, input UpdateStudentInput) (*Student, error)
	Delete(ctx context.Context, id int64) error
}

type SQLRepository struct {
	base *repository.Base
}

func NewRepository(client *db.Client) *SQLRepository {
	return &SQLRepository{base: repository.NewBase(client)}
}

func (r *SQLRepository) List(ctx context.Context) ([]Student, error) {
	if r.base == nil || !r.base.Enabled() {
		return []Student{seedStudent()}, nil
	}
	const query = `SELECT id, student_number, full_name, class_id, level_id, department_id, username, is_active, created_at, updated_at FROM students ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Student, 0)
	for rows.Next() {
		student, err := scanStudentRows(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *student)
	}
	return items, rows.Err()
}

func (r *SQLRepository) Get(ctx context.Context, id int64) (*Student, error) {
	if r.base == nil || !r.base.Enabled() {
		student := seedStudent()
		if student.ID != id {
			return nil, ErrNotFound
		}
		return &student, nil
	}
	const query = `SELECT id, student_number, full_name, class_id, level_id, department_id, username, is_active, created_at, updated_at FROM students WHERE id = ? LIMIT 1`
	return scanStudentRow(r.base.Executor(nil).QueryRowContext(ctx, query, id))
}

func (r *SQLRepository) Create(ctx context.Context, input CreateStudentInput, passwordHash string) (*Student, error) {
	if r.base == nil || !r.base.Enabled() {
		student := seedStudent()
		student.ID = 2
		student.StudentNumber = input.StudentNumber
		student.FullName = input.FullName
		student.ClassID = input.ClassID
		student.LevelID = input.LevelID
		student.DepartmentID = input.DepartmentID
		student.Username = input.Username
		student.IsActive = input.IsActive
		return &student, nil
	}
	const query = `INSERT INTO students (student_number, full_name, class_id, level_id, department_id, username, password_hash, is_active) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.StudentNumber, input.FullName, input.ClassID, input.LevelID, input.DepartmentID, input.Username, passwordHash, input.IsActive)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, id)
}

func (r *SQLRepository) Update(ctx context.Context, id int64, input UpdateStudentInput) (*Student, error) {
	if r.base == nil || !r.base.Enabled() {
		student := seedStudent()
		student.ID = id
		student.FullName = input.FullName
		student.ClassID = input.ClassID
		student.LevelID = input.LevelID
		student.DepartmentID = input.DepartmentID
		student.IsActive = input.IsActive
		return &student, nil
	}
	const query = `UPDATE students SET full_name = ?, class_id = ?, level_id = ?, department_id = ?, is_active = ? WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.FullName, input.ClassID, input.LevelID, input.DepartmentID, input.IsActive, id)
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
	return r.Get(ctx, id)
}

func (r *SQLRepository) Delete(ctx context.Context, id int64) error {
	if r.base == nil || !r.base.Enabled() {
		return nil
	}
	const query = `DELETE FROM students WHERE id = ?`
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

func scanStudentRows(rows *sql.Rows) (*Student, error) {
	student := &Student{}
	var isActive bool
	if err := rows.Scan(&student.ID, &student.StudentNumber, &student.FullName, &student.ClassID, &student.LevelID, &student.DepartmentID, &student.Username, &isActive, &student.CreatedAt, &student.UpdatedAt); err != nil {
		return nil, err
	}
	student.IsActive = isActive
	return student, nil
}

func scanStudentRow(row *sql.Row) (*Student, error) {
	student := &Student{}
	var isActive bool
	if err := row.Scan(&student.ID, &student.StudentNumber, &student.FullName, &student.ClassID, &student.LevelID, &student.DepartmentID, &student.Username, &isActive, &student.CreatedAt, &student.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	student.IsActive = isActive
	return student, nil
}

func seedStudent() Student {
	return Student{ID: 1, StudentNumber: "S-0001", FullName: "Siswa Contoh", ClassID: 1, LevelID: 1, DepartmentID: 1, Username: "student1", IsActive: true}
}