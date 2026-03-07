package students

import "time"

type Student struct {
	ID           int64     `json:"id"`
	StudentNumber string   `json:"student_number"`
	FullName     string    `json:"full_name"`
	ClassID      int64     `json:"class_id"`
	LevelID      int64     `json:"level_id"`
	DepartmentID int64     `json:"department_id"`
	Username     string    `json:"username"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateStudentInput struct {
	StudentNumber string `json:"student_number"`
	FullName      string `json:"full_name"`
	ClassID       int64  `json:"class_id"`
	LevelID       int64  `json:"level_id"`
	DepartmentID  int64  `json:"department_id"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	IsActive      bool   `json:"is_active"`
}

type UpdateStudentInput struct {
	FullName     string `json:"full_name"`
	ClassID      int64  `json:"class_id"`
	LevelID      int64  `json:"level_id"`
	DepartmentID int64  `json:"department_id"`
	IsActive     bool   `json:"is_active"`
}