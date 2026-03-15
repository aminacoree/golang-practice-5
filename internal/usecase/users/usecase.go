package users

import (
	"strings"

	"practice-5/internal/apperrors"
	"practice-5/internal/repository"
	"practice-5/pkg/modules"
)

type Usecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) *Usecase {
	return &Usecase{repo: repo}
}

func (u *Usecase) ListUsers(filters modules.ListUsersFilters) (*modules.PaginatedUsersResponse, error) {
	filters.Name = strings.TrimSpace(filters.Name)
	filters.Email = strings.TrimSpace(filters.Email)
	filters.Gender = strings.TrimSpace(filters.Gender)

	if filters.Limit <= 0 {
		filters.Limit = 10
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	return u.repo.ListUsers(filters)
}

func (u *Usecase) GetCommonFriends(userID, otherUserID int) ([]modules.User, error) {
	if userID == otherUserID {
		return nil, apperrors.ErrSameUserRequest
	}

	return u.repo.GetCommonFriends(userID, otherUserID)
}
