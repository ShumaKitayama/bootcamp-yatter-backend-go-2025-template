package yweet

import (
	"context"
	"yatter-backend-go/app/domain/object/yweet"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/usecase/query"
)

type GetYweetUseCase interface {
	GetYweetByID(ctx context.Context, id uint64) (*yweet.Yweet, error)
}

var _ GetYweetUseCase = (*GetYweetUseCaseImpl)(nil)

type GetYweetUseCaseImpl struct {
	yweetRepo         repository.Yweet
	yweetQueryService query.YweetQueryService
}

func NewGetYweetUseCase(
	yweetRepo repository.Yweet,
	yweetQueryService query.YweetQueryService,
) *GetYweetUseCaseImpl {
	return &GetYweetUseCaseImpl{
		yweetRepo:         yweetRepo,
		yweetQueryService: yweetQueryService,
	}
}

func (uc *GetYweetUseCaseImpl) GetYweetByID(ctx context.Context, id uint64) (*yweet.Yweet, error) {
	return uc.yweetRepo.FindByID(ctx, id)
}
