package handler

import (
	"net/http"

    "github.com/gin-gonic/gin"
    "github.com/samgopher/task-manager_1/internal/model"
    "github.com/samgopher/task-manager_1/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}
func NewAuthHandler(authService *service.AuthService) *AuthHandler  {
	return &AuthHandler{authService: authService}
}
func (h *AuthHandler) Register(c *gin.Context)  {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"Error": err.Error()})
		return 
	}
	resp, err := h.authService.Register(req)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return 

	}
		c.JSON(http.StatusCreated, resp)
}
func (h *AuthHandler) Login(c *gin.Context)  {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err !=nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return 
	}
	resp, err := h.authService.Login(req)
	if err != nil {
		 c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
type TaskHandler struct {
	taskService *service.TaskService
}
func NewTaskHandler(taskService *service.TaskService) *TaskHandler  {
	return &TaskHandler{taskService: taskService}
}
func (h *TaskHandler) Create(c *gin.Context) {
    userID := c.GetString("user_id")
    var req model.CreateTaskRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    task, err := h.taskService.Create(userID, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, task)
}
func (h *TaskHandler) GetAll(c *gin.Context) {
    userID := c.GetString("user_id")
    tasks, err := h.taskService.GetAll(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    if tasks == nil {
        tasks = []model.Task{}
    }
    c.JSON(http.StatusOK, gin.H{"tasks": tasks, "count": len(tasks)})
}
func (h *TaskHandler) GetByID(c *gin.Context) {
    userID := c.GetString("user_id")
    taskID := c.Param("id")
    task, err := h.taskService.GetByID(taskID, userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) Update(c *gin.Context) {
    userID := c.GetString("user_id")
    taskID := c.Param("id")
    var req model.UpdateTaskRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    task, err := h.taskService.Update(taskID, userID, req)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) Delete(c *gin.Context) {
    userID := c.GetString("user_id")
    taskID := c.Param("id")
    if err := h.taskService.Delete(taskID, userID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "task deleted"})
}