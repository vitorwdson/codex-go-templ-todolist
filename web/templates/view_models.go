package templates

import "github.com/vitorwdson/codex-go-templ-todolist/internal/db/sqlc"

type LoginPageData struct {
	Error      string
	Email      string
	RememberMe bool
}

type RegisterPageData struct {
	Error string
	Email string
}

type DashboardPageData struct {
	Error     string
	UserEmail string
	Tasks     []sqlc.Task
}
