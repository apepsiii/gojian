package auth

import "time"

func seedAdminUser() *User {
	return &User{
		ID:           1,
		Username:     "admin",
		PasswordHash: "$2a$10$4fQfJQwPkQ0J0Y8O4x/9meFeN3l8z0JrVN6a8GN28AL/fOHnqd7q2",
		DisplayName:  "System Administrator",
		Role:         "admin",
		IsActive:     true,
		CreatedAt:    time.Unix(0, 0).UTC(),
		UpdatedAt:    time.Unix(0, 0).UTC(),
	}
}