package main

import (
	"fmt"
	"log"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/vitorwdson/codex-go-templ-todolist/internal/auth"
	"github.com/vitorwdson/codex-go-templ-todolist/internal/config"
	"github.com/vitorwdson/codex-go-templ-todolist/internal/db"
	"github.com/vitorwdson/codex-go-templ-todolist/internal/db/sqlc"
	apphttp "github.com/vitorwdson/codex-go-templ-todolist/internal/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	database, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}()

	queries := sqlc.New(database)

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())

	store := sessions.NewCookieStore([]byte(cfg.SessionAuthKey), []byte(cfg.SessionEncKey))
	store.Options = auth.SessionOptions(cfg.SessionMaxAge, cfg.IsProduction())
	e.Use(session.Middleware(store))

	e.Static("/static", "web/static")
	apphttp.SetupRoutes(e, database, queries, cfg)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("server listening at http://localhost%s", addr)
	if err := e.Start(addr); err != nil {
		log.Fatalf("start server: %v", err)
	}
}
