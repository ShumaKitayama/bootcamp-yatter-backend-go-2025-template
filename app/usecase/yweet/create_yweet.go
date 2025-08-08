package yweet

import (
	"context"
	"yatter-backend-go/app/domain/object/yweet"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/usecase/transactor"
	"yatter-backend-go/pkg/errors"
)

type CreateYweetRequest struct {
	AccountID uint64
	Content   string
	Images    []ImageAttachmentRequest
}

type ImageAttachmentRequest struct {
	ImageID     uint64
	Description string
}

type CreateYweetUseCase interface {
	CreateYweet(ctx context.Context, req *CreateYweetRequest) (*yweet.Yweet, error)
}

var _ CreateYweetUseCase = (*CreateYweetUseCaseImpl)(nil)

type CreateYweetUseCaseImpl struct {
	yweetRepo  repository.Yweet
	transactor transactor.Transactor
}

func NewCreateYweetUseCase(
	yweetRepo repository.Yweet,
	transactor transactor.Transactor,
) *CreateYweetUseCaseImpl {
	return &CreateYweetUseCaseImpl{
		yweetRepo:  yweetRepo,
		transactor: transactor,
	}
}

func (uc *CreateYweetUseCaseImpl) CreateYweet(ctx context.Context, req *CreateYweetRequest) (*yweet.Yweet, error) {
	result, err := uc.transactor.TransactionWithValue(ctx, func(ctx context.Context) (any, error) {
		// Yweetオブジェクトを作成
		yweetObj, err := yweet.NewYweet(req.AccountID, req.Content)
		if err != nil {
			return nil, err
		}

		// 画像添付情報を作成
		var attachments []*yweet.ImageAttachment
		for _, imgReq := range req.Images {
			description := &imgReq.Description
			if imgReq.Description == "" {
				description = nil
			}

			attachment, err := yweet.NewImageAttachment(
				imgReq.ImageID,
				generateImageURL(imgReq.ImageID), // URLを生成する関数
				description,
			)
			if err != nil {
				return nil, err
			}
			attachments = append(attachments, attachment)
		}

		err = yweetObj.SetImageAttachments(attachments)
		if err != nil {
			return nil, err
		}

		// Yweetを保存
		savedYweet, err := uc.yweetRepo.Insert(ctx, yweetObj)
		if err != nil {
			return nil, err
		}

		return savedYweet, nil
	})
	if err != nil {
		return nil, err
	}

	yweetObj, ok := result.(*yweet.Yweet)
	if !ok {
		return nil, errors.ErrInternal.WithDevMessage("failed to cast result to yweet.Yweet")
	}

	return yweetObj, nil
}

// generateImageURL は画像IDからURLを生成する
// 実際の実装では、画像ストレージサービスのURLを生成する
func generateImageURL(_ uint64) string {
	// 仮実装: 実際のプロジェクトでは適切なURL生成ロジックを実装
	return "string"
}
