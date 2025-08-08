package query

import (
	"context"
	"time"
)

type YweetQueryService interface {
	GetYweetByID(ctx context.Context, id uint64) (yweetData *YweetDataDTO, err error)
	GetTimelineYweets(ctx context.Context, userID uint64, onlyImage bool, offset int, limit int) ([]*YweetDataDTO, error)
}

type YweetDataDTO struct {
	ID               uint64                     `db:"id"`
	Content          string                     `db:"content"`
	CreatedAt        time.Time                  `db:"created_at"`
	UserID           uint64                     `db:"user_id"`
	Username         string                     `db:"username"`
	DisplayName      *string                    `db:"display_name"`
	UserCreatedAt    time.Time                  `db:"user_created_at"`
	Avatar           *string                    `db:"avatar"`
	Header           *string                    `db:"header"`
	Note             *string                    `db:"note"`
	ImageAttachments []ImageAttachmentDataDTO   `db:"-"`
}

type ImageAttachmentDataDTO struct {
	ID          uint64     `db:"id"`
	ImageID     uint64     `db:"image_id"`
	Type        string     `db:"type"`
	URL         string     `db:"url"`
	Description *string    `db:"description"`
	CreatedAt   time.Time  `db:"created_at"`
}
