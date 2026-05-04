package httpapp

import (
	"database/sql"
	"errors"
	"fmt"
	stdhttp "net/http"
	"strings"

	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"

	"github.com/vitorwdson/codex-go-templ-todolist/internal/auth"
	"github.com/vitorwdson/codex-go-templ-todolist/internal/config"
	"github.com/vitorwdson/codex-go-templ-todolist/internal/db/sqlc"
	"github.com/vitorwdson/codex-go-templ-todolist/web/templates"
)

type AuthHandler struct {
	queries *sqlc.Queries
	cfg     config.Config
}

func NewAuthHandler(queries *sqlc.Queries, cfg config.Config) *AuthHandler {
	return &AuthHandler{queries: queries, cfg: cfg}
}

func (h *AuthHandler) ShowRegister(c echo.Context) error {
	data := templates.RegisterPageData{}
	return render(c, stdhttp.StatusOK, templates.RegisterPage(data))
}

func (h *AuthHandler) Register(c echo.Context) error {
	email := normalizeEmail(c.FormValue("email"))
	password := c.FormValue("password")

	if email == "" || password == "" {
		data := templates.RegisterPageData{Error: "Email and password are required.", Email: email}
		return render(c, stdhttp.StatusBadRequest, templates.RegisterPage(data))
	}

	if len(password) < 8 {
		data := templates.RegisterPageData{Error: "Password must have at least 8 characters.", Email: email}
		return render(c, stdhttp.StatusBadRequest, templates.RegisterPage(data))
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		data := templates.RegisterPageData{Error: "Could not process password.", Email: email}
		return render(c, stdhttp.StatusInternalServerError, templates.RegisterPage(data))
	}

	_, err = h.queries.CreateUser(c.Request().Context(), sqlc.CreateUserParams{
		Email:        email,
		PasswordHash: string(hash),
	})
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			data := templates.RegisterPageData{Error: "An account with this email already exists.", Email: email}
			return render(c, stdhttp.StatusConflict, templates.RegisterPage(data))
		}

		data := templates.RegisterPageData{Error: "Could not create account.", Email: email}
		return render(c, stdhttp.StatusInternalServerError, templates.RegisterPage(data))
	}

	return c.Redirect(stdhttp.StatusSeeOther, "/login")
}

func (h *AuthHandler) ShowLogin(c echo.Context) error {
	data := templates.LoginPageData{}
	return render(c, stdhttp.StatusOK, templates.LoginPage(data))
}

func (h *AuthHandler) Login(c echo.Context) error {
	email := normalizeEmail(c.FormValue("email"))
	password := c.FormValue("password")
	rememberMe := c.FormValue("remember_me") == "1"

	if email == "" || password == "" {
		data := templates.LoginPageData{Error: "Email and password are required.", Email: email, RememberMe: rememberMe}
		return render(c, stdhttp.StatusBadRequest, templates.LoginPage(data))
	}

	user, err := h.queries.GetUserByEmail(c.Request().Context(), email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			data := templates.LoginPageData{Error: "Invalid email or password.", Email: email, RememberMe: rememberMe}
			return render(c, stdhttp.StatusUnauthorized, templates.LoginPage(data))
		}

		data := templates.LoginPageData{Error: "Could not process login.", Email: email, RememberMe: rememberMe}
		return render(c, stdhttp.StatusInternalServerError, templates.LoginPage(data))
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		data := templates.LoginPageData{Error: "Invalid email or password.", Email: email, RememberMe: rememberMe}
		return render(c, stdhttp.StatusUnauthorized, templates.LoginPage(data))
	}

	sess, err := session.Get(auth.SessionName, c)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}

	maxAge := h.cfg.SessionMaxAge
	if rememberMe {
		maxAge = h.cfg.SessionRememberMaxAge
	}

	sess.Options = auth.SessionOptions(maxAge, h.cfg.IsProduction())
	sess.Values[auth.SessionUserIDKey] = user.ID

	if err := sess.Save(c.Request(), c.Response()); err != nil {
		return fmt.Errorf("save session: %w", err)
	}

	return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
}

func (h *AuthHandler) Logout(c echo.Context) error {
	sess, err := session.Get(auth.SessionName, c)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}

	for key := range sess.Values {
		delete(sess.Values, key)
	}

	sess.Options = auth.SessionOptions(-1, h.cfg.IsProduction())
	if err := sess.Save(c.Request(), c.Response()); err != nil {
		return fmt.Errorf("save session: %w", err)
	}

	return c.Redirect(stdhttp.StatusSeeOther, "/login")
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
