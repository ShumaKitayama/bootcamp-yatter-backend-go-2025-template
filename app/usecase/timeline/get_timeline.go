package timeline

import (
	"context"
	"yatter-backend-go/app/domain/object/yweet"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/usecase/query"
)

var _ GetTimelineUseCase = (*GetTimelineUseCaseImpl)(nil)

type GetTimelineUseCaseImpl struct {
	yweetRepo         repository.Yweet
	yweetQueryService query.YweetQueryService
}

func NewGetTimelineUseCase(
	yweetRepo repository.Yweet,
	yweetQueryService query.YweetQueryService,
) *GetTimelineUseCaseImpl {
	return &GetTimelineUseCaseImpl{
		yweetRepo:         yweetRepo,
		yweetQueryService: yweetQueryService,
	}
}

func (uc *GetTimelineUseCaseImpl) GetHomeTimeline(ctx context.Context, userID uint64, onlyImage bool, offset int, limit int) ([]*yweet.Yweet, error) {
	// タイムラインのyweetsを取得（実際の実装では、フォローしているユーザーのyweetsを取得）
	// 今回は簡単のため、全てのyweetsを取得
	yweetsData, err := uc.yweetQueryService.GetTimelineYweets(ctx, userID, onlyImage, offset, limit)
	if err != nil {
		return nil, err
	}

	// DTOからドメインオブジェクトに変換
	var yweets []*yweet.Yweet
	for _, yweetData := range yweetsData {
		// 画像添付ファイルを変換
		var imageAttachments []yweet.ImageAttachment
		for _, attachmentData := range yweetData.ImageAttachments {
			attachment, err := yweet.ReconstructImageAttachment(
				attachmentData.ID,
				yweetData.ID,
				attachmentData.ImageID,
				attachmentData.Type,
				attachmentData.URL,
				attachmentData.Description,
				attachmentData.CreatedAt,
			)
			if err != nil {
				return nil, err
			}
			imageAttachments = append(imageAttachments, *attachment)
		}

		// Yweetオブジェクトを再構築
		yweetObj, err := yweet.ReconstructYweet(
			yweetData.ID,
			yweetData.UserID,
			yweetData.Content,
			yweetData.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		// 画像添付ファイルを設定
		err = yweetObj.SetImageAttachments(convertToPointers(imageAttachments))
		if err != nil {
			return nil, err
		}

		yweets = append(yweets, yweetObj)
	}

	return yweets, nil
}

// convertToPointers は ImageAttachment のスライスをポインタのスライスに変換する
func convertToPointers(attachments []yweet.ImageAttachment) []*yweet.ImageAttachment {
	result := make([]*yweet.ImageAttachment, len(attachments))
	for i := range attachments {
		result[i] = &attachments[i]
	}
	return result
}
