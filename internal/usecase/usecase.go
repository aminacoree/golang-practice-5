package usecase

import (
	"practice-5/internal/repository"
	usersusecase "practice-5/internal/usecase/users"
	"practice-5/pkg/modules"
)

type UserUsecase interface {
	ListUsers(filters modules.ListUsersFilters) (*modules.PaginatedUsersResponse, error)
	GetCommonFriends(userID, otherUserID int) ([]modules.User, error)
}

type Usecases struct {
	Users UserUsecase
}

func NewUsecases(repos *repository.Repositories) *Usecases {
	return &Usecases{
		Users: usersusecase.NewUserUsecase(repos.Users),
	}
}
