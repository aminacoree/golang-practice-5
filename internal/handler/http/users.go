package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"practice-5/internal/apperrors"
	"practice-5/internal/usecase"
	"practice-5/pkg/modules"
)

type Handler struct {
	users usecase.UserUsecase
}

func NewHandler(users usecase.UserUsecase) *Handler {
	return &Handler{users: users}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.Healthcheck)
	mux.HandleFunc("GET /users", h.ListUsers)
	mux.HandleFunc("GET /users/common-friends", h.GetCommonFriends)
}

func (h *Handler) Healthcheck(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	filters, err := parseListUsersFilters(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	response, err := h.users.ListUsers(filters)
	if err != nil {
		if errors.Is(err, apperrors.ErrUnsupportedSortBy) || errors.Is(err, apperrors.ErrInvalidQuery) {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) GetCommonFriends(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	userID, err := parsePositiveInt(query.Get("user_id"), "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	otherUserID, err := parsePositiveInt(query.Get("other_user_id"), "other_user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	friends, err := h.users.GetCommonFriends(userID, otherUserID)
	if err != nil {
		if errors.Is(err, apperrors.ErrSameUserRequest) {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"user_id":       userID,
		"other_user_id": otherUserID,
		"count":         len(friends),
		"friends":       friends,
	})
}

func parseListUsersFilters(r *http.Request) (modules.ListUsersFilters, error) {
	query := r.URL.Query()

	limit, err := parseNonNegativeIntWithDefault(query.Get("limit"), 10)
	if err != nil {
		return modules.ListUsersFilters{}, fmt.Errorf("%w: %v", apperrors.ErrInvalidQuery, err)
	}
	if limit <= 0 {
		return modules.ListUsersFilters{}, fmt.Errorf("%w: limit must be greater than 0", apperrors.ErrInvalidQuery)
	}
	if limit > 100 {
		return modules.ListUsersFilters{}, fmt.Errorf("%w: limit must be less than or equal to 100", apperrors.ErrInvalidQuery)
	}

	offset, err := parseNonNegativeIntWithDefault(query.Get("offset"), 0)
	if err != nil {
		return modules.ListUsersFilters{}, fmt.Errorf("%w: %v", apperrors.ErrInvalidQuery, err)
	}

	filters := modules.ListUsersFilters{
		Name:   strings.TrimSpace(query.Get("name")),
		Email:  strings.TrimSpace(query.Get("email")),
		Gender: strings.TrimSpace(query.Get("gender")),
		Limit:  limit,
		Offset: offset,
	}

	if idValue := strings.TrimSpace(query.Get("id")); idValue != "" {
		id, err := parsePositiveInt(idValue, "id")
		if err != nil {
			return modules.ListUsersFilters{}, err
		}
		filters.ID = &id
	}

	if birthDateValue := strings.TrimSpace(query.Get("birth_date")); birthDateValue != "" {
		birthDate, err := time.Parse("2006-01-02", birthDateValue)
		if err != nil {
			return modules.ListUsersFilters{}, fmt.Errorf("%w: birth_date must be in YYYY-MM-DD format", apperrors.ErrInvalidQuery)
		}
		filters.BirthDate = &birthDate
	}

	orderBy, err := parseOrderBy(strings.TrimSpace(query.Get("order_by")))
	if err != nil {
		return modules.ListUsersFilters{}, err
	}
	filters.OrderBy = orderBy

	return filters, nil
}

func parseOrderBy(raw string) ([]modules.SortField, error) {
	if raw == "" {
		return nil, nil
	}

	chunks := strings.Split(raw, ",")
	orderBy := make([]modules.SortField, 0, len(chunks))

	for _, chunk := range chunks {
		item := strings.TrimSpace(chunk)
		if item == "" {
			return nil, fmt.Errorf("%w: order_by contains an empty value", apperrors.ErrInvalidQuery)
		}

		sortField := modules.SortField{}
		switch {
		case strings.HasPrefix(item, "-"):
			sortField.Field = strings.TrimPrefix(item, "-")
			sortField.Desc = true
		case strings.Contains(item, ":"):
			parts := strings.SplitN(item, ":", 2)
			sortField.Field = strings.TrimSpace(parts[0])
			direction := strings.ToLower(strings.TrimSpace(parts[1]))
			if direction != "asc" && direction != "desc" {
				return nil, fmt.Errorf("%w: order direction must be asc or desc", apperrors.ErrInvalidQuery)
			}
			sortField.Desc = direction == "desc"
		default:
			sortField.Field = item
		}

		sortField.Field = strings.ToLower(strings.TrimSpace(sortField.Field))
		if sortField.Field == "" {
			return nil, fmt.Errorf("%w: order_by field cannot be empty", apperrors.ErrInvalidQuery)
		}

		orderBy = append(orderBy, sortField)
	}

	return orderBy, nil
}

func parsePositiveInt(raw, field string) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%w: %s must be a positive integer", apperrors.ErrInvalidQuery, field)
	}

	return value, nil
}

func parseNonNegativeIntWithDefault(raw string, fallback int) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, errors.New("value must be a non-negative integer")
	}

	return value, nil
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
