package httpapp

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/labstack/echo/v4"
)

func toNullString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}

	return sql.NullString{String: value, Valid: true}
}

func isHTMXRequest(hxRequestHeader string) bool {
	return hxRequestHeader == "true"
}

func setHTMXToastTrigger(c echo.Context, message, toastType string) error {
	payload := map[string]any{
		"ui:showToast": map[string]string{
			"message": message,
			"type":    toastType,
		},
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal htmx trigger: %w", err)
	}

	c.Response().Header().Set("HX-Trigger", string(encoded))
	return nil
}
