package auth

import (
	"net/http"

	"github.com/gorilla/sessions"
)

const (
	SessionName      = "todolist_session"
	SessionUserIDKey = "user_id"
)

func SessionOptions(maxAge int, secure bool) *sessions.Options {
	return &sessions.Options{
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
	}
}

func UserIDFromSessionValue(v any) (int64, bool) {
	switch id := v.(type) {
	case int64:
		return id, true
	case int:
		return int64(id), true
	case int32:
		return int64(id), true
	case float64:
		return int64(id), true
	default:
		return 0, false
	}
}
