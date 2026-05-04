package httpapp

import (
	"database/sql"
	stdhttp "net/http"

	"github.com/labstack/echo/v4"

	"github.com/vitorwdson/codex-go-templ-todolist/internal/config"
	"github.com/vitorwdson/codex-go-templ-todolist/internal/db/sqlc"
)

func SetupRoutes(e *echo.Echo, db *sql.DB, queries *sqlc.Queries, cfg config.Config) {
	authHandler := NewAuthHandler(queries, cfg)
	taskHandler := NewTaskHandler(db, queries)

	e.GET("/", func(c echo.Context) error {
		return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
	})

	e.GET("/register", authHandler.ShowRegister)
	e.POST("/register", authHandler.Register)

	e.GET("/login", authHandler.ShowLogin)
	e.POST("/login", authHandler.Login)

	authenticated := e.Group("")
	authenticated.Use(RequireAuth())
	authenticated.GET("/tasks", taskHandler.Dashboard)
	authenticated.POST("/tasks", taskHandler.CreateTask)
	authenticated.POST("/tasks/reorder", taskHandler.ReorderTasks)
	authenticated.POST("/tasks/:id/complete", taskHandler.CompleteTask)
	authenticated.POST("/tasks/:id/delete", taskHandler.DeleteTask)
	authenticated.POST("/logout", authHandler.Logout)
}
