package modules

import "time"

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Gender    string    `json:"gender"`
	BirthDate time.Time `json:"birth_date"`
}

type SortField struct {
	Field string
	Desc  bool
}

type ListUsersFilters struct {
	ID        *int
	Name      string
	Email     string
	Gender    string
	BirthDate *time.Time
	Limit     int
	Offset    int
	OrderBy   []SortField
}

type PaginatedUsersResponse struct {
	Data       []User `json:"data"`
	TotalCount int    `json:"total_count"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}
