package httpapp

import (
	"database/sql"
	"fmt"
	stdhttp "net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/vitorwdson/codex-go-templ-todolist/internal/db/sqlc"
	"github.com/vitorwdson/codex-go-templ-todolist/web/templates"
)

type TaskHandler struct {
	db      *sql.DB
	queries *sqlc.Queries
}

func NewTaskHandler(db *sql.DB, queries *sqlc.Queries) *TaskHandler {
	return &TaskHandler{db: db, queries: queries}
}

func (h *TaskHandler) Dashboard(c echo.Context) error {
	userID, ok := CurrentUserID(c)
	if !ok {
		return c.Redirect(stdhttp.StatusSeeOther, "/login")
	}

	user, err := h.queries.GetUserByID(c.Request().Context(), userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}

	tasks, err := h.queries.ListActiveTasksByUser(c.Request().Context(), userID)
	if err != nil {
		return fmt.Errorf("list tasks: %w", err)
	}

	data := templates.DashboardPageData{
		Error:     strings.TrimSpace(c.QueryParam("error")),
		UserEmail: user.Email,
		Tasks:     tasks,
	}

	return render(c, stdhttp.StatusOK, templates.DashboardPage(data))
}

func (h *TaskHandler) CreateTask(c echo.Context) error {
	userID, ok := CurrentUserID(c)
	if !ok {
		return c.Redirect(stdhttp.StatusSeeOther, "/login")
	}

	title := strings.TrimSpace(c.FormValue("title"))
	description := strings.TrimSpace(c.FormValue("description"))

	if title == "" {
		if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
			return h.renderTasksPanel(c, userID, stdhttp.StatusBadRequest, "Task title is required")
		}

		return c.Redirect(stdhttp.StatusSeeOther, "/tasks?error=Task+title+is+required")
	}

	params := sqlc.CreateTaskParams{
		UserID:      userID,
		Title:       title,
		Description: toNullString(description),
	}

	if _, err := h.queries.CreateTask(c.Request().Context(), params); err != nil {
		return fmt.Errorf("create task: %w", err)
	}

	if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
		if err := setHTMXToastTrigger(c, "Task added", "success"); err != nil {
			return err
		}

		return h.renderTasksPanel(c, userID, stdhttp.StatusOK, "")
	}

	return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
}

func (h *TaskHandler) CompleteTask(c echo.Context) error {
	userID, ok := CurrentUserID(c)
	if !ok {
		return c.Redirect(stdhttp.StatusSeeOther, "/login")
	}

	taskID, err := parseTaskID(c.Param("id"))
	if err != nil {
		if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
			return h.renderTasksPanel(c, userID, stdhttp.StatusBadRequest, "Invalid task id")
		}

		return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
	}

	if err := h.queries.CompleteTask(c.Request().Context(), sqlc.CompleteTaskParams{ID: taskID, UserID: userID}); err != nil {
		return fmt.Errorf("complete task: %w", err)
	}

	if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
		if err := setHTMXToastTrigger(c, "Task completed", "success"); err != nil {
			return err
		}

		return h.renderTasksPanel(c, userID, stdhttp.StatusOK, "")
	}

	return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
}

func (h *TaskHandler) DeleteTask(c echo.Context) error {
	userID, ok := CurrentUserID(c)
	if !ok {
		return c.Redirect(stdhttp.StatusSeeOther, "/login")
	}

	taskID, err := parseTaskID(c.Param("id"))
	if err != nil {
		if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
			return h.renderTasksPanel(c, userID, stdhttp.StatusBadRequest, "Invalid task id")
		}

		return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
	}

	if err := h.queries.SoftDeleteTask(c.Request().Context(), sqlc.SoftDeleteTaskParams{ID: taskID, UserID: userID}); err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
		if err := setHTMXToastTrigger(c, "Task deleted", "success"); err != nil {
			return err
		}

		return h.renderTasksPanel(c, userID, stdhttp.StatusOK, "")
	}

	return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
}

func (h *TaskHandler) ReorderTasks(c echo.Context) error {
	userID, ok := CurrentUserID(c)
	if !ok {
		if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
			c.Response().Header().Set("HX-Redirect", "/login")
			return c.NoContent(stdhttp.StatusUnauthorized)
		}

		return c.Redirect(stdhttp.StatusSeeOther, "/login")
	}

	formParams, err := c.FormParams()
	if err != nil {
		return fmt.Errorf("read form params: %w", err)
	}

	rawTaskIDs := formParams["task_ids"]
	if len(rawTaskIDs) == 0 {
		if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
			return h.renderTasksPanel(c, userID, stdhttp.StatusBadRequest, "Invalid task order")
		}

		return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
	}

	orderedIDs, err := parseOrderedTaskIDs(rawTaskIDs)
	if err != nil {
		if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
			return h.renderTasksPanel(c, userID, stdhttp.StatusBadRequest, "Invalid task order")
		}

		return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
	}

	currentTaskIDs, err := h.queries.ListActiveTaskIDsByUser(c.Request().Context(), userID)
	if err != nil {
		return fmt.Errorf("list active task ids: %w", err)
	}

	if len(orderedIDs) != len(currentTaskIDs) {
		if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
			return h.renderTasksPanel(c, userID, stdhttp.StatusBadRequest, "Invalid task order")
		}

		return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
	}

	currentSet := make(map[int64]struct{}, len(currentTaskIDs))
	for _, id := range currentTaskIDs {
		currentSet[id] = struct{}{}
	}

	for _, id := range orderedIDs {
		if _, exists := currentSet[id]; !exists {
			if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
				return h.renderTasksPanel(c, userID, stdhttp.StatusBadRequest, "Invalid task order")
			}

			return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
		}
	}

	if orderedIDsEqual(orderedIDs, currentTaskIDs) {
		if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
			return h.renderTasksPanel(c, userID, stdhttp.StatusOK, "")
		}

		return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
	}

	tx, err := h.db.BeginTx(c.Request().Context(), nil)
	if err != nil {
		return fmt.Errorf("begin reorder transaction: %w", err)
	}

	txQueries := h.queries.WithTx(tx)
	for idx, taskID := range orderedIDs {
		position := int64(idx + 1)
		if err := txQueries.UpdateTaskPosition(c.Request().Context(), sqlc.UpdateTaskPositionParams{
			Position: position,
			ID:       taskID,
			UserID:   userID,
		}); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("update task position: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit reorder transaction: %w", err)
	}

	if isHTMXRequest(c.Request().Header.Get("HX-Request")) {
		if err := setHTMXToastTrigger(c, "Order saved", "success"); err != nil {
			return err
		}

		return h.renderTasksPanel(c, userID, stdhttp.StatusOK, "")
	}

	return c.Redirect(stdhttp.StatusSeeOther, "/tasks")
}

func (h *TaskHandler) renderTasksPanel(c echo.Context, userID int64, statusCode int, message string) error {
	tasks, err := h.queries.ListActiveTasksByUser(c.Request().Context(), userID)
	if err != nil {
		return fmt.Errorf("list tasks: %w", err)
	}

	data := templates.DashboardPageData{Error: message, Tasks: tasks}
	return render(c, statusCode, templates.TasksPanel(data))
}

func parseTaskID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid task id")
	}

	return id, nil
}

func parseOrderedTaskIDs(raw []string) ([]int64, error) {
	ids := make([]int64, 0, len(raw))
	seen := make(map[int64]struct{}, len(raw))

	for _, entry := range raw {
		parsed, err := strconv.ParseInt(strings.TrimSpace(entry), 10, 64)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("invalid task id")
		}

		if _, exists := seen[parsed]; exists {
			return nil, fmt.Errorf("duplicate task id")
		}

		seen[parsed] = struct{}{}
		ids = append(ids, parsed)
	}

	return ids, nil
}

func orderedIDsEqual(ordered, current []int64) bool {
	if len(ordered) != len(current) {
		return false
	}

	for i := range ordered {
		if ordered[i] != current[i] {
			return false
		}
	}

	return true
}
