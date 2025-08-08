package query

import (
	"context"
	usecasequery "yatter-backend-go/app/usecase/query"

	"github.com/jmoiron/sqlx"
)

type UserQueryServiceImpl struct {
	db *sqlx.DB
}

func NewUserQueryService(db *sqlx.DB) *UserQueryServiceImpl {
	return &UserQueryServiceImpl{db: db}
}

func (u *UserQueryServiceImpl) GetSingleUserByUsername(
	ctx context.Context,
	username string,
) (*usecasequery.UserDataDTO, error) {
	var userDTO usecasequery.UserDataDTO

	err := u.db.GetContext(ctx, &userDTO,
		`SELECT id, username, display_name, avatar, header, note, created_at FROM user WHERE username = ?`,
		username,
	)

	if err != nil {
		return nil, err
	}

	return &userDTO, nil
}

func (u *UserQueryServiceImpl) GetSingleUserByID(
	ctx context.Context,
	id uint64,
) (*usecasequery.UserDataDTO, error) {
	var userDTO usecasequery.UserDataDTO

	err := u.db.GetContext(ctx, &userDTO,
		`SELECT id, username, display_name, avatar, header, note, created_at FROM user WHERE id = ?`,
		id,
	)

	if err != nil {
		return nil, err
	}

	return &userDTO, nil
}
