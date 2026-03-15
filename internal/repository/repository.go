package repository

import (
	"practice-5/internal/repository/_postgres"
	userpostgres "practice-5/internal/repository/_postgres/users"
	"practice-5/pkg/modules"
)

type UserRepository interface {
	ListUsers(filters modules.ListUsersFilters) (*modules.PaginatedUsersResponse, error)
	GetCommonFriends(userID, otherUserID int) ([]modules.User, error)
}

type Repositories struct {
	Users UserRepository
}

func NewRepositories(db *_postgres.Dialect) *Repositories {
	return &Repositories{
		Users: userpostgres.NewUserRepository(db),
	}
}
