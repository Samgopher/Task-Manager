package repository

import (
	"database/sql"
	"fmt"
	"time"
	"github.com/google/uuid"
    "github.com/samgopher/task-manager_1/internal/model"
)

type UserRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
    return &UserRepository{db: db}
}

func (r *UserRepository) Create(email, passwordHash string) (*model.User, error) {
    user := &model.User{
        ID:        uuid.New().String(),
        Email:     email,
        Password:  passwordHash,
        CreatedAt: time.Now(),
    }
    query := `INSERT INTO users (id, email, password_hash, created_at) 
              VALUES ($1, $2, $3, $4)`
    _, err := r.db.Exec(query, user.ID, user.Email, user.Password, user.CreatedAt)
    if err != nil {
        return nil, fmt.Errorf("create user: %w", err)
    }
    return user, nil
}

func (r *UserRepository) FindByEmail(email string)(*model.User, error) {
	user := &model.User{}
	query := `SELECT id, email, password_hash, created_at 
              FROM users WHERE email = $1`
	err := r.db.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Password, &user.CreatedAt,
	)		  
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}
type TaskRepository struct {
    db *sql.DB
}

	func NewTaskRepository(db *sql.DB) *TaskRepository {
   		 return &TaskRepository{db: db}
}
	func (r *TaskRepository) Create(userID string, req model.CreateTaskRequest) (*model.Task, error) {
   		 task := &model.Task{
        ID:          uuid.New().String(),
        UserID:      userID,
        Title:       req.Title,
        Description: req.Description,
        Status:      "todo",
        Priority:    req.Priority,
        DueDate:     req.DueDate,
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    }
   		 if task.Priority == "" {
      		  task.Priority = "medium"
    }
    	query := `INSERT INTO tasks 
              (id, user_id, title, description, status, priority, due_date, created_at, updated_at)
              VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
   		 _, err := r.db.Exec(query, task.ID, task.UserID, task.Title, task.Description,
        task.Status, task.Priority, task.DueDate, task.CreatedAt, task.UpdatedAt)
   		if err != nil {
        return nil, fmt.Errorf("create task: %w", err)
    }
    	return task, nil
}
		func (r *TaskRepository) FindAllByUser(userID string) ([]model.Task, error) {
    query := `SELECT id, user_id, title, description, status, priority, due_date, created_at, updated_at
              FROM tasks WHERE user_id = $1 ORDER BY created_at DESC`
    rows, err := r.db.Query(query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var tasks []model.Task
    for rows.Next() {
        var t model.Task
        err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description,
            &t.Status, &t.Priority, &t.DueDate, &t.CreatedAt, &t.UpdatedAt)
        if err != nil {
            return nil, err
        }
        tasks = append(tasks, t)
    }
    return tasks, nil
}

func (r *TaskRepository) FindByID(taskID, userID string) (*model.Task, error) {
    task := &model.Task{}
    query := `SELECT id, user_id, title, description, status, priority, due_date, created_at, updated_at
              FROM tasks WHERE id = $1 AND user_id = $2`
    err := r.db.QueryRow(query, taskID, userID).Scan(
        &task.ID, &task.UserID, &task.Title, &task.Description,
        &task.Status, &task.Priority, &task.DueDate, &task.CreatedAt, &task.UpdatedAt,
    )
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return task, err
}

func (r *TaskRepository) Update(taskID, userID string, req model.UpdateTaskRequest) (*model.Task, error) {
    task, err := r.FindByID(taskID, userID)
    if err != nil || task == nil {
        return nil, err
    }
    if req.Title != nil       { task.Title = *req.Title }
    if req.Description != nil { task.Description = *req.Description }
    if req.Status != nil      { task.Status = *req.Status }
    if req.Priority != nil    { task.Priority = *req.Priority }
    if req.DueDate != nil     { task.DueDate = req.DueDate }
    task.UpdatedAt = time.Now()

    query := `UPDATE tasks SET title=$1, description=$2, status=$3, priority=$4, 
              due_date=$5, updated_at=$6 WHERE id=$7 AND user_id=$8`
    _, err = r.db.Exec(query, task.Title, task.Description, task.Status,
        task.Priority, task.DueDate, task.UpdatedAt, taskID, userID)
    return task, err
}

func (r *TaskRepository) Delete(taskID, userID string) error {
    _, err := r.db.Exec(`DELETE FROM tasks WHERE id=$1 AND user_id=$2`, taskID, userID)
    return err
}