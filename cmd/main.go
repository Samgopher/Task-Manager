package main

import (
    "database/sql"
    "log"
    "os"

    "github.com/gin-gonic/gin"
    _ "github.com/lib/pq"
    "github.com/samgopher/task-manager_1/internal/handler"
    "github.com/samgopher/task-manager_1/internal/middleware"
    "github.com/samgopher/task-manager_1/internal/repository"
    "github.com/samgopher/task-manager_1/internal/service"
)
func main() {
    dbURL := os.Getenv("DATABASE_URL")
    if dbURL == "" {
        dbURL = "postgres://postgres:postgres@localhost:5432/taskmanager?sslmode=disable"
    }

    db, err := sql.Open("postgres", dbURL)
    if err != nil {
        log.Fatal("failed to connect to database:", err)
    }
    defer db.Close()

    if err := db.Ping(); err != nil {
        log.Fatal("database not reachable:", err)
    }
    log.Println("connected to database")

    // Repositories
    userRepo := repository.NewUserRepository(db)
    taskRepo := repository.NewTaskRepository(db)

    // Services
    authService := service.NewAuthService(userRepo)
    taskService := service.NewTaskService(taskRepo)

    // Handlers
    authHandler := handler.NewAuthHandler(authService)
    taskHandler := handler.NewTaskHandler(taskService)

    r := gin.Default()

    r.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })

    // Auth routes (بدون نیاز به توکن)
    auth := r.Group("/api/v1/auth")
    {
        auth.POST("/register", authHandler.Register)
        auth.POST("/login", authHandler.Login)
    }

    // Task routes (نیاز به توکن دارن)
    tasks := r.Group("/api/v1/tasks")
    tasks.Use(middleware.Auth())
    {
        tasks.POST("", taskHandler.Create)
        tasks.GET("", taskHandler.GetAll)
        tasks.GET("/:id", taskHandler.GetByID)
        tasks.PUT("/:id", taskHandler.Update)
        tasks.DELETE("/:id", taskHandler.Delete)
    }

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    log.Printf("server running on :%s", port)
    r.Run(":" + port)
}
