package timeline

import (
	"context"
	"yatter-backend-go/app/domain/object/yweet"
)

type GetTimelineUseCase interface {
	GetHomeTimeline(ctx context.Context, userID uint64, onlyImage bool, offset int, limit int) ([]*yweet.Yweet, error)
}

