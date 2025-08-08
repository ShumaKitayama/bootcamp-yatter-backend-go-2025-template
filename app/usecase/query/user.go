package query

import (
	"context"
	"time"
)

type UserQueryService interface {
	GetSingleUserByUsername(ctx context.Context, username string) (userData *UserDataDTO, err error)
	GetSingleUserByID(ctx context.Context, id uint64) (userData *UserDataDTO, err error)
}

type UserDataDTO struct {
	ID             uint64    `db:"id"`
	Username       string    `db:"username"`
	DisplayName    *string   `db:"display_name"`
	CreatedAt      time.Time `db:"created_at"`
	FollowersCount uint64    `db:"followers_count"`
	FollowingCount uint64    `db:"following_count"`
	Note           *string   `db:"note"`
	Avatar         *string   `db:"avatar"`
	Header         *string   `db:"header"`
}
