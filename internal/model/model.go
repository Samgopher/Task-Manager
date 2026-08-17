package model

import "time"

type User struct {
    ID        string    `json:"id" db:"id"`
    Email     string    `json:"email" db:"email"`
    Password  string    `json:"-" db:"password_hash"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Task struct {
	ID          string     `json:"id" db:"id"`
    UserID      string     `json:"user_id" db:"user_id"`
    Title       string     `json:"title" db:"title"`
    Description string     `json:"description" db:"description"`
    Status      string     `json:"status" db:"status"`
    Priority    string     `json:"priority" db:"priority"`
    DueDate     *time.Time `json:"due_date,omitempty" db:"due_date"`
    CreatedAt   time.Time  `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type CreateTaskRequest struct {
    Title       string     `json:"title" binding:"required,min=1,max=200"`
    Description string     `json:"description"`
    Priority    string     `json:"priority" binding:"oneof=low medium high"`
    DueDate     *time.Time `json:"due_date"`
}

type UpdateTaskRequest struct {
    Title       *string    `json:"title"`
    Description *string    `json:"description"`
    Status      *string    `json:"status"`
    Priority    *string    `json:"priority"`
    DueDate     *time.Time `json:"due_date"`
}

type RegisterRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=8"`
}

type LoginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
    Token string `json:"token"`
    User  User   `json:"user"`
}