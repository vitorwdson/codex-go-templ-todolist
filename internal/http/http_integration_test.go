package httpapp

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"

	"github.com/vitorwdson/codex-go-templ-todolist/internal/auth"
	"github.com/vitorwdson/codex-go-templ-todolist/internal/config"
	dbpkg "github.com/vitorwdson/codex-go-templ-todolist/internal/db"
	"github.com/vitorwdson/codex-go-templ-todolist/internal/db/sqlc"
)

const hxRequestHeader = "HX-Request"

func TestLoginSessionMaxAge_Default(t *testing.T) {
	e, _, queries := setupTestApp(t)

	const (
		email    = "user@example.com"
		password = "password123"
	)

	_ = createTestUser(t, queries, email, password)

	rec := performFormRequest(t, e, http.MethodPost, "/login", url.Values{
		"email":    {email},
		"password": {password},
	})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected status %d, got %d", http.StatusSeeOther, rec.Code)
	}

	if got := rec.Header().Get(echo.HeaderLocation); got != "/tasks" {
		t.Fatalf("expected redirect to /tasks, got %q", got)
	}

	cookie := mustSessionCookie(t, rec)
	if cookie.MaxAge != 43200 {
		t.Fatalf("expected max-age 43200, got %d", cookie.MaxAge)
	}
}

func TestLoginSessionMaxAge_RememberMe(t *testing.T) {
	e, _, queries := setupTestApp(t)

	const (
		email    = "user@example.com"
		password = "password123"
	)

	_ = createTestUser(t, queries, email, password)

	rec := performFormRequest(t, e, http.MethodPost, "/login", url.Values{
		"email":       {email},
		"password":    {password},
		"remember_me": {"1"},
	})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected status %d, got %d", http.StatusSeeOther, rec.Code)
	}

	if got := rec.Header().Get(echo.HeaderLocation); got != "/tasks" {
		t.Fatalf("expected redirect to /tasks, got %q", got)
	}

	cookie := mustSessionCookie(t, rec)
	if cookie.MaxAge != 2592000 {
		t.Fatalf("expected max-age 2592000, got %d", cookie.MaxAge)
	}
}

func TestUnauthenticatedTasksRedirectsToLogin(t *testing.T) {
	e, _, _ := setupTestApp(t)

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected status %d, got %d", http.StatusSeeOther, rec.Code)
	}

	if got := rec.Header().Get(echo.HeaderLocation); got != "/login" {
		t.Fatalf("expected redirect to /login, got %q", got)
	}
}

func TestTaskCompletionIsUserScoped(t *testing.T) {
	e, _, queries := setupTestApp(t)

	user1 := createTestUser(t, queries, "owner@example.com", "password123")
	user2Email := "other@example.com"
	user2Password := "password123"
	_ = createTestUser(t, queries, user2Email, user2Password)

	task, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{
		UserID:      user1.ID,
		Title:       "Owner task",
		Description: sql.NullString{},
	})
	if err != nil {
		t.Fatalf("create owner task: %v", err)
	}

	loginRec := performFormRequest(t, e, http.MethodPost, "/login", url.Values{
		"email":    {user2Email},
		"password": {user2Password},
	})
	sessionCookie := mustSessionCookie(t, loginRec)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+toString(task.ID)+"/complete", strings.NewReader(""))
	req.AddCookie(sessionCookie)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected status %d, got %d", http.StatusSeeOther, rec.Code)
	}

	tasks, err := queries.ListActiveTasksByUser(context.Background(), user1.ID)
	if err != nil {
		t.Fatalf("list owner tasks: %v", err)
	}

	ownerTask := findTaskByID(tasks, task.ID)
	if ownerTask == nil {
		t.Fatalf("expected owner task %d to exist", task.ID)
	}

	if ownerTask.IsCompleted {
		t.Fatalf("expected owner task %d to remain incomplete", task.ID)
	}
}

func TestHTMXCreateTaskReturnsTasksPanelFragment(t *testing.T) {
	e, _, queries := setupTestApp(t)

	const (
		email    = "user@example.com"
		password = "password123"
	)

	_ = createTestUser(t, queries, email, password)
	loginRec := performFormRequest(t, e, http.MethodPost, "/login", url.Values{
		"email":    {email},
		"password": {password},
	})
	sessionCookie := mustSessionCookie(t, loginRec)

	rec := performFormRequestWithCookieAndHeaders(t, e, http.MethodPost, "/tasks", url.Values{
		"title":       {"Write integration test"},
		"description": {"with htmx"},
	}, sessionCookie, map[string]string{hxRequestHeader: "true"})

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	assertToastTrigger(t, rec, "Task added", "success")

	body, err := io.ReadAll(rec.Result().Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	if !strings.Contains(string(body), `id="tasks-panel"`) {
		t.Fatalf("expected tasks panel fragment in response body")
	}

	if !strings.Contains(string(body), "Write integration test") {
		t.Fatalf("expected created task title in response body")
	}
}

func TestCreateTaskAssignsPositionPerUser(t *testing.T) {
	_, _, queries := setupTestApp(t)

	owner := createTestUser(t, queries, "owner@example.com", "password123")
	other := createTestUser(t, queries, "other@example.com", "password123")

	if _, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{
		UserID:      owner.ID,
		Title:       "owner task 1",
		Description: sql.NullString{},
	}); err != nil {
		t.Fatalf("create owner task 1: %v", err)
	}

	if _, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{
		UserID:      owner.ID,
		Title:       "owner task 2",
		Description: sql.NullString{},
	}); err != nil {
		t.Fatalf("create owner task 2: %v", err)
	}

	if _, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{
		UserID:      other.ID,
		Title:       "other task 1",
		Description: sql.NullString{},
	}); err != nil {
		t.Fatalf("create other task 1: %v", err)
	}

	ownerTasks, err := queries.ListActiveTasksByUser(context.Background(), owner.ID)
	if err != nil {
		t.Fatalf("list owner tasks: %v", err)
	}

	if len(ownerTasks) != 2 {
		t.Fatalf("expected 2 owner tasks, got %d", len(ownerTasks))
	}

	if ownerTasks[0].Position != 1 || ownerTasks[1].Position != 2 {
		t.Fatalf("expected owner positions [1,2], got [%d,%d]", ownerTasks[0].Position, ownerTasks[1].Position)
	}

	otherTasks, err := queries.ListActiveTasksByUser(context.Background(), other.ID)
	if err != nil {
		t.Fatalf("list other tasks: %v", err)
	}

	if len(otherTasks) != 1 {
		t.Fatalf("expected 1 other task, got %d", len(otherTasks))
	}

	if otherTasks[0].Position != 1 {
		t.Fatalf("expected other user first position to be 1, got %d", otherTasks[0].Position)
	}
}

func TestReorderTasksUpdatesPositions(t *testing.T) {
	e, _, queries := setupTestApp(t)

	const (
		email    = "user@example.com"
		password = "password123"
	)

	user := createTestUser(t, queries, email, password)
	sessionCookie := loginAndGetSessionCookie(t, e, email, password)

	first, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{UserID: user.ID, Title: "Task 1", Description: sql.NullString{}})
	if err != nil {
		t.Fatalf("create first task: %v", err)
	}

	second, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{UserID: user.ID, Title: "Task 2", Description: sql.NullString{}})
	if err != nil {
		t.Fatalf("create second task: %v", err)
	}

	third, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{UserID: user.ID, Title: "Task 3", Description: sql.NullString{}})
	if err != nil {
		t.Fatalf("create third task: %v", err)
	}

	rec := performFormRequestWithCookieAndHeaders(t, e, http.MethodPost, "/tasks/reorder", url.Values{
		"task_ids": {toString(third.ID), toString(first.ID), toString(second.ID)},
	}, sessionCookie, map[string]string{hxRequestHeader: "true"})

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	assertToastTrigger(t, rec, "Order saved", "success")

	ids, err := queries.ListActiveTaskIDsByUser(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("list reordered ids: %v", err)
	}

	expected := []int64{third.ID, first.ID, second.ID}
	if !orderedIDsEqual(ids, expected) {
		t.Fatalf("expected reordered ids %v, got %v", expected, ids)
	}
}

func TestReorderTasksRejectsInvalidOrForeignIDs(t *testing.T) {
	e, _, queries := setupTestApp(t)

	owner := createTestUser(t, queries, "owner@example.com", "password123")
	other := createTestUser(t, queries, "other@example.com", "password123")
	sessionCookie := loginAndGetSessionCookie(t, e, "owner@example.com", "password123")

	ownerFirst, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{UserID: owner.ID, Title: "Owner task 1", Description: sql.NullString{}})
	if err != nil {
		t.Fatalf("create owner task 1: %v", err)
	}

	ownerSecond, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{UserID: owner.ID, Title: "Owner task 2", Description: sql.NullString{}})
	if err != nil {
		t.Fatalf("create owner task 2: %v", err)
	}

	foreignTask, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{UserID: other.ID, Title: "Other task", Description: sql.NullString{}})
	if err != nil {
		t.Fatalf("create foreign task: %v", err)
	}

	rec := performFormRequestWithCookieAndHeaders(t, e, http.MethodPost, "/tasks/reorder", url.Values{
		"task_ids": {toString(ownerSecond.ID), toString(foreignTask.ID), toString(ownerFirst.ID)},
	}, sessionCookie, map[string]string{hxRequestHeader: "true"})

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	ids, err := queries.ListActiveTaskIDsByUser(context.Background(), owner.ID)
	if err != nil {
		t.Fatalf("list owner ids: %v", err)
	}

	expected := []int64{ownerFirst.ID, ownerSecond.ID}
	if !orderedIDsEqual(ids, expected) {
		t.Fatalf("expected owner ids %v to remain unchanged, got %v", expected, ids)
	}
}

func TestReorderTasksNoOpWhenOrderUnchanged(t *testing.T) {
	e, _, queries := setupTestApp(t)

	const (
		email    = "user@example.com"
		password = "password123"
	)

	user := createTestUser(t, queries, email, password)
	sessionCookie := loginAndGetSessionCookie(t, e, email, password)

	first, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{UserID: user.ID, Title: "Task 1", Description: sql.NullString{}})
	if err != nil {
		t.Fatalf("create first task: %v", err)
	}

	second, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{UserID: user.ID, Title: "Task 2", Description: sql.NullString{}})
	if err != nil {
		t.Fatalf("create second task: %v", err)
	}

	rec := performFormRequestWithCookieAndHeaders(t, e, http.MethodPost, "/tasks/reorder", url.Values{
		"task_ids": {toString(first.ID), toString(second.ID)},
	}, sessionCookie, map[string]string{hxRequestHeader: "true"})

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Header().Get("HX-Trigger"); got != "" {
		t.Fatalf("expected no HX-Trigger for no-op reorder, got %q", got)
	}

	ids, err := queries.ListActiveTaskIDsByUser(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("list active ids: %v", err)
	}

	expected := []int64{first.ID, second.ID}
	if !orderedIDsEqual(ids, expected) {
		t.Fatalf("expected unchanged ids %v, got %v", expected, ids)
	}
}

func TestUnauthenticatedHTMXTasksReturnsHXRedirect(t *testing.T) {
	e, _, _ := setupTestApp(t)

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	req.Header.Set(hxRequestHeader, "true")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	if got := rec.Header().Get("HX-Redirect"); got != "/login" {
		t.Fatalf("expected HX-Redirect to /login, got %q", got)
	}
}

func TestHTMXCompleteTaskReturnsToastTrigger(t *testing.T) {
	e, _, queries := setupTestApp(t)

	const (
		email    = "user@example.com"
		password = "password123"
	)

	user := createTestUser(t, queries, email, password)
	sessionCookie := loginAndGetSessionCookie(t, e, email, password)

	task, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{
		UserID:      user.ID,
		Title:       "Finish report",
		Description: sql.NullString{},
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	rec := performFormRequestWithCookieAndHeaders(t, e, http.MethodPost, "/tasks/"+toString(task.ID)+"/complete", url.Values{}, sessionCookie, map[string]string{hxRequestHeader: "true"})

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	assertToastTrigger(t, rec, "Task completed", "success")
}

func TestHTMXDeleteTaskReturnsToastTrigger(t *testing.T) {
	e, _, queries := setupTestApp(t)

	const (
		email    = "user@example.com"
		password = "password123"
	)

	user := createTestUser(t, queries, email, password)
	sessionCookie := loginAndGetSessionCookie(t, e, email, password)

	task, err := queries.CreateTask(context.Background(), sqlc.CreateTaskParams{
		UserID:      user.ID,
		Title:       "Delete me",
		Description: sql.NullString{},
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	rec := performFormRequestWithCookieAndHeaders(t, e, http.MethodPost, "/tasks/"+toString(task.ID)+"/delete", url.Values{}, sessionCookie, map[string]string{hxRequestHeader: "true"})

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	assertToastTrigger(t, rec, "Task deleted", "success")
}

func setupTestApp(t *testing.T) (*echo.Echo, *sql.DB, *sqlc.Queries) {
	t.Helper()

	databasePath := filepath.Join(t.TempDir(), "test.db")
	database, err := dbpkg.Open(databasePath)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	t.Cleanup(func() {
		_ = database.Close()
	})

	if err := applyTestSchema(database); err != nil {
		t.Fatalf("apply test schema: %v", err)
	}

	queries := sqlc.New(database)

	cfg := config.Config{
		AppEnv:                "development",
		SessionName:           auth.SessionName,
		SessionAuthKey:        strings.Repeat("a", 32),
		SessionEncKey:         strings.Repeat("b", 32),
		SessionMaxAge:         43200,
		SessionRememberMaxAge: 2592000,
	}

	e := echo.New()
	store := sessions.NewCookieStore([]byte(cfg.SessionAuthKey), []byte(cfg.SessionEncKey))
	store.Options = auth.SessionOptions(cfg.SessionMaxAge, cfg.IsProduction())
	e.Use(session.Middleware(store))
	SetupRoutes(e, database, queries, cfg)

	return e, database, queries
}

func applyTestSchema(database *sql.DB) error {
	statements := []string{
		`CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT NOT NULL COLLATE NOCASE UNIQUE,
			password_hash TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			description TEXT,
			position INTEGER NOT NULL DEFAULT 0,
			is_completed BOOLEAN NOT NULL DEFAULT FALSE,
			deleted_at DATETIME,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`,
		`CREATE INDEX idx_tasks_user_deleted_at ON tasks(user_id, deleted_at);`,
		`CREATE INDEX idx_tasks_user_is_completed ON tasks(user_id, is_completed);`,
		`CREATE INDEX idx_tasks_user_deleted_at_position ON tasks(user_id, deleted_at, position);`,
	}

	for _, stmt := range statements {
		if _, err := database.Exec(stmt); err != nil {
			return err
		}
	}

	return nil
}

func createTestUser(t *testing.T, queries *sqlc.Queries, email, password string) sqlc.User {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user, err := queries.CreateUser(context.Background(), sqlc.CreateUserParams{
		Email:        strings.ToLower(strings.TrimSpace(email)),
		PasswordHash: string(hash),
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	return user
}

func loginAndGetSessionCookie(t *testing.T, e *echo.Echo, email, password string) *http.Cookie {
	t.Helper()

	loginRec := performFormRequest(t, e, http.MethodPost, "/login", url.Values{
		"email":    {email},
		"password": {password},
	})

	return mustSessionCookie(t, loginRec)
}

func performFormRequest(t *testing.T, e *echo.Echo, method, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	return rec
}

func performFormRequestWithCookieAndHeaders(
	t *testing.T,
	e *echo.Echo,
	method,
	path string,
	form url.Values,
	cookie *http.Cookie,
	headers map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)
	if cookie != nil {
		req.AddCookie(cookie)
	}

	for key, val := range headers {
		req.Header.Set(key, val)
	}

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	return rec
}

func mustSessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == auth.SessionName {
			return cookie
		}
	}

	t.Fatalf("session cookie %q not found", auth.SessionName)
	return nil
}

func findTaskByID(tasks []sqlc.Task, id int64) *sqlc.Task {
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}

	return nil
}

func toString(id int64) string {
	return strconv.FormatInt(id, 10)
}

func assertToastTrigger(t *testing.T, rec *httptest.ResponseRecorder, expectedMessage, expectedType string) {
	t.Helper()

	rawTrigger := rec.Header().Get("HX-Trigger")
	if rawTrigger == "" {
		t.Fatalf("expected HX-Trigger header to be set")
	}

	var payload map[string]map[string]string
	if err := json.Unmarshal([]byte(rawTrigger), &payload); err != nil {
		t.Fatalf("unmarshal HX-Trigger header: %v", err)
	}

	toastPayload, ok := payload["ui:showToast"]
	if !ok {
		t.Fatalf("expected ui:showToast payload, got %v", payload)
	}

	if got := toastPayload["message"]; got != expectedMessage {
		t.Fatalf("expected toast message %q, got %q", expectedMessage, got)
	}

	if got := toastPayload["type"]; got != expectedType {
		t.Fatalf("expected toast type %q, got %q", expectedType, got)
	}
}
