package service 

import (
	"errors"
	"os"
	"time"
	"github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    "github.com/samgopher/task-manager_1/internal/model"
    "github.com/samgopher/task-manager_1/internal/repository"
)

type AuthService struct {
	userRepo *repository.UserRepository
}
func NewAuthService(userRepo *repository.UserRepository) *AuthService  {
	return &AuthService{userRepo: userRepo}
}
func (s *AuthService) Register(req model.RegisterRequest) (*model.AuthResponse, error) {
    existing, _ := s.userRepo.FindByEmail(req.Email)
    if existing != nil {
        return nil, errors.New("email already in use")
    }
    hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }
    user, err := s.userRepo.Create(req.Email, string(hash))
    if err != nil {
        return nil, err
    }
    token, err := generateToken(user.ID)
    if err != nil {
        return nil, err
    }
    return &model.AuthResponse{Token: token, User: *user}, nil
}
func (s *AuthService) Login(req model.LoginRequest) (*model.AuthResponse, error) {
    user, err := s.userRepo.FindByEmail(req.Email)
    if err != nil || user == nil {
        return nil, errors.New("invalid credentials")
    }
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
        return nil, errors.New("invalid credentials")
    }
    token, err := generateToken(user.ID)
    if err != nil {
        return nil, err
    }
    return &model.AuthResponse{Token: token, User: *user}, nil
}
func generateToken(userID string) (string, error) {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        secret = "dev-secret-change-in-production"
    }
    claims := jwt.MapClaims{
        "user_id": userID,
        "exp":     time.Now().Add(24 * time.Hour).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}

func ValidateToken(tokenStr string) (string, error) {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        secret = "dev-secret-change-in-production"
    }
    token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
        if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, errors.New("unexpected signing method")
        }
        return []byte(secret), nil
    })
    if err != nil || !token.Valid {
        return "", errors.New("invalid token")
    }
    claims, ok := token.Claims.(jwt.MapClaims)
    if !ok {
        return "", errors.New("invalid claims")
    }
    userID, ok := claims["user_id"].(string)
    if !ok {
        return "", errors.New("invalid user_id claim")
    }
    return userID, nil
}
type TaskService struct {
	taskRepo *repository.TaskRepository
}
func NewTaskService(taskRepo *repository.TaskRepository) *TaskService  {
	return &TaskService{taskRepo: taskRepo}
}
func (s *TaskService) Create(userID string, req model.CreateTaskRequest) (*model.Task, error)  {
	return s.taskRepo.Create(userID, req)
}
func (s *TaskService) GetAll(userID string) ([]model.Task, error) {
    return s.taskRepo.FindAllByUser(userID)
}
func (s *TaskService) GetByID(taskID, userID string) (*model.Task, error)  {
	task, err := s.taskRepo.FindByID(taskID, userID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("Not Found!!")
	}
	return task, nil 
}
func (s *TaskService) Update(taskID, userID string, req model.UpdateTaskRequest)(*model.Task, error)  {
	task, err := s.taskRepo.Update(taskID, userID, req)
	if err != nil {
		return nil, err
	}
	if task == nil  {
		return nil, errors.New("Task Not Found!")
	}
	return task, nil
}
func (s *TaskService) Delete(taskID, userID string) error  {
	return s.taskRepo.Delete(taskID, userID)
}

