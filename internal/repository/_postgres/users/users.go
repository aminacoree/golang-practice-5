package users

import (
	"context"
	"fmt"
	"strings"
	"time"

	"practice-5/internal/apperrors"
	"practice-5/internal/repository/_postgres"
	"practice-5/pkg/modules"
)

type Repository struct {
	db               *_postgres.Dialect
	executionTimeout time.Duration
}

func NewUserRepository(db *_postgres.Dialect) *Repository {
	return &Repository{
		db:               db,
		executionTimeout: 5 * time.Second,
	}
}

func (r *Repository) ListUsers(filters modules.ListUsersFilters) (*modules.PaginatedUsersResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.executionTimeout)
	defer cancel()

	whereSQL, args := buildWhereClause(filters)

	var totalCount int
	countQuery := `SELECT COUNT(*) FROM users u` + whereSQL
	if err := r.db.DB.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount); err != nil {
		return nil, err
	}

	orderSQL, err := buildOrderClause(filters.OrderBy)
	if err != nil {
		return nil, err
	}

	selectArgs := append(append([]any{}, args...), filters.Limit, filters.Offset)
	query := fmt.Sprintf(`
		SELECT u.id, u.name, u.email, u.gender, u.birth_date
		FROM users u
		%s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereSQL, orderSQL, len(args)+1, len(args)+2)

	rows, err := r.db.DB.QueryContext(ctx, query, selectArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]modules.User, 0, filters.Limit)
	for rows.Next() {
		var user modules.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Gender, &user.BirthDate); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &modules.PaginatedUsersResponse{
		Data:       users,
		TotalCount: totalCount,
		Limit:      filters.Limit,
		Offset:     filters.Offset,
	}, nil
}

func (r *Repository) GetCommonFriends(userID, otherUserID int) ([]modules.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.executionTimeout)
	defer cancel()

	query := `
		SELECT DISTINCT u.id, u.name, u.email, u.gender, u.birth_date
		FROM user_friends uf1
		JOIN user_friends uf2 ON uf1.friend_id = uf2.friend_id
		JOIN users u ON u.id = uf1.friend_id
		WHERE uf1.user_id = $1
			AND uf2.user_id = $2
		ORDER BY u.id ASC
	`

	rows, err := r.db.DB.QueryContext(ctx, query, userID, otherUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	friends := make([]modules.User, 0)
	for rows.Next() {
		var user modules.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Gender, &user.BirthDate); err != nil {
			return nil, err
		}
		friends = append(friends, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return friends, nil
}

func buildWhereClause(filters modules.ListUsersFilters) (string, []any) {
	clauses := make([]string, 0, 5)
	args := make([]any, 0, 5)

	if filters.ID != nil {
		args = append(args, *filters.ID)
		clauses = append(clauses, fmt.Sprintf("u.id = $%d", len(args)))
	}
	if filters.Name != "" {
		args = append(args, "%"+filters.Name+"%")
		clauses = append(clauses, fmt.Sprintf("u.name ILIKE $%d", len(args)))
	}
	if filters.Email != "" {
		args = append(args, "%"+filters.Email+"%")
		clauses = append(clauses, fmt.Sprintf("u.email ILIKE $%d", len(args)))
	}
	if filters.Gender != "" {
		args = append(args, filters.Gender)
		clauses = append(clauses, fmt.Sprintf("LOWER(u.gender) = LOWER($%d)", len(args)))
	}
	if filters.BirthDate != nil {
		args = append(args, *filters.BirthDate)
		clauses = append(clauses, fmt.Sprintf("u.birth_date = $%d", len(args)))
	}

	if len(clauses) == 0 {
		return "", args
	}

	return " WHERE " + strings.Join(clauses, " AND "), args
}

func buildOrderClause(orderBy []modules.SortField) (string, error) {
	if len(orderBy) == 0 {
		return "u.id ASC", nil
	}

	allowedColumns := map[string]string{
		"id":         "u.id",
		"name":       "u.name",
		"email":      "u.email",
		"gender":     "u.gender",
		"birth_date": "u.birth_date",
	}

	parts := make([]string, 0, len(orderBy))
	for _, item := range orderBy {
		column, ok := allowedColumns[item.Field]
		if !ok {
			return "", fmt.Errorf("%w: %s", apperrors.ErrUnsupportedSortBy, item.Field)
		}

		direction := "ASC"
		if item.Desc {
			direction = "DESC"
		}

		parts = append(parts, column+" "+direction)
	}

	return strings.Join(parts, ", "), nil
}
