package users_service

import (
	"context"
	"fmt"

	"github.com/Selery17/Kim-repository/internal/core/domain"
)

func (s *UsersService) GetUser(
	ctx context.Context,
	id int,
) (domain.User, error) {
	user, err := s.usersRepository.GetUser(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user from repositorty:%w", err)
	}
	return user, nil
}
