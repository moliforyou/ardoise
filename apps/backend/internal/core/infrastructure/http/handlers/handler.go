package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ardoise/apps/backend/internal/core/application"
	"ardoise/apps/backend/internal/core/domain"
	"ardoise/apps/backend/internal/core/infrastructure/http/middleware"
)

// APIHandler holds the application-layer services and is the receiver for all HTTP handler methods.
type APIHandler struct {
	expenseService *application.ExpenseService
	userService    *application.UserService
	groupService   *application.GroupService
}

// NewAPIHandler wires the services into an APIHandler.
func NewAPIHandler(es *application.ExpenseService, us *application.UserService, gs *application.GroupService) *APIHandler {
	return &APIHandler{
		expenseService: es,
		userService:    us,
		groupService:   gs,
	}
}

func decodeJSON[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var body T
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return body, err
	}
	return body, nil
}

func validateAndDecode[T interface{ Validate() error }](w http.ResponseWriter, r *http.Request) (T, error) {
	cmd, err := decodeJSON[T](w, r)
	if err != nil {
		return cmd, err
	}
	if err := cmd.Validate(); err != nil {
		body, _ := json.Marshal(map[string]string{"error": err.Error()})
		http.Error(w, string(body), http.StatusBadRequest)
		return cmd, err
	}
	return cmd, nil
}

func getAuthUserID(r *http.Request) (string, error) {
	id, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || id == "" {
		return "", domain.ErrUnauthorized
	}
	return id, nil
}

func parsePage(r *http.Request) domain.Page {
	limit := 20
	if s := r.URL.Query().Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	var cursor time.Time
	var cursorID string
	if s := r.URL.Query().Get("cursor"); s != "" {
		if idx := strings.Index(s, "|"); idx != -1 {
			if t, err := time.Parse(time.RFC3339Nano, s[:idx]); err == nil {
				cursor = t
				cursorID = s[idx+1:]
			}
		} else {
			if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
				cursor = t
			}
		}
	}
	return domain.Page{Limit: limit, Cursor: cursor, CursorID: cursorID}
}
