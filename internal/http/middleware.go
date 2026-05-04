package httpapp

import (
	stdhttp "net/http"

	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"

	"github.com/vitorwdson/codex-go-templ-todolist/internal/auth"
)

const currentUserIDContextKey = "current_user_id"

func RequireAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			sess, err := session.Get(auth.SessionName, c)
			if err != nil {
				if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
					c.Response().Header().Set("HX-Redirect", "/login")
					return c.NoContent(stdhttp.StatusUnauthorized)
				}

				return c.Redirect(stdhttp.StatusSeeOther, "/login")
			}

			userID, ok := auth.UserIDFromSessionValue(sess.Values[auth.SessionUserIDKey])
			if !ok || userID <= 0 {
				if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
					c.Response().Header().Set("HX-Redirect", "/login")
					return c.NoContent(stdhttp.StatusUnauthorized)
				}

				return c.Redirect(stdhttp.StatusSeeOther, "/login")
			}

			c.Set(currentUserIDContextKey, userID)
			return next(c)
		}
	}
}

func CurrentUserID(c echo.Context) (int64, bool) {
	v := c.Get(currentUserIDContextKey)
	if v == nil {
		return 0, false
	}

	id, ok := v.(int64)
	if !ok {
		return 0, false
	}

	return id, true
}
