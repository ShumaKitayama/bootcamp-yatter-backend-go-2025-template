package user

import (
	"context"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/usecase/query"
	usecasequery "yatter-backend-go/app/usecase/query"
)

type GetUserUsecase interface {
	GetSingleUserByUsername(ctx context.Context, username string) (userData *usecasequery.UserDataDTO, err error)
}

type UserUsecaseImpl struct {
	userRepo         repository.User
	userQueryService usecasequery.UserQueryService
}

func NewUserGetUsecase(
	userRepo repository.User,
	userQueryService usecasequery.UserQueryService,
) *UserUsecaseImpl {
	return &UserUsecaseImpl{
		userRepo:         userRepo,
		userQueryService: userQueryService,
	}
}

func (uc *UserUsecaseImpl) GetSingleUserByUsername(ctx context.Context, username string) (userData *query.UserDataDTO, err error) {
	user, err := uc.userQueryService.GetSingleUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return user, nil
}
