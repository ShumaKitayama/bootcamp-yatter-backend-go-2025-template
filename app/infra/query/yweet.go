package query

import (
	"context"
	usecasequery "yatter-backend-go/app/usecase/query"

	"github.com/jmoiron/sqlx"
)

type YweetQueryServiceImpl struct {
	db *sqlx.DB
}

func NewYweetQueryService(db *sqlx.DB) *YweetQueryServiceImpl {
	return &YweetQueryServiceImpl{db: db}
}

func (y *YweetQueryServiceImpl) GetYweetByID(
	ctx context.Context,
	id uint64,
) (*usecasequery.YweetDataDTO, error) {
	var yweetDTO usecasequery.YweetDataDTO

	err := y.db.GetContext(ctx, &yweetDTO,
		`SELECT 
			y.id, y.content, y.created_at,
			u.id as user_id, u.username, u.display_name, u.avatar, u.header, u.note, u.created_at as user_created_at
		 FROM yweet y 
		 JOIN user u ON y.account_id = u.id 
		 WHERE y.id = ?`,
		id,
	)

	if err != nil {
		return nil, err
	}

	// 画像添付情報を取得
	var attachments []usecasequery.ImageAttachmentDataDTO
	err = y.db.SelectContext(ctx, &attachments,
		`SELECT id, image_id, type, url, description, created_at FROM image_attachment WHERE yweet_id = ?`,
		id,
	)
	if err != nil {
		return nil, err
	}

	yweetDTO.ImageAttachments = attachments

	return &yweetDTO, nil
}

func (y *YweetQueryServiceImpl) GetTimelineYweets(ctx context.Context, userID uint64, onlyImage bool, offset int, limit int) ([]*usecasequery.YweetDataDTO, error) {
	// ベースクエリ
	baseQuery := `
		SELECT 
			y.id, y.content, y.created_at,
			u.id as user_id, u.username, u.display_name, u.avatar, u.header, u.note, u.created_at as user_created_at
		FROM yweet y
		JOIN user u ON y.account_id = u.id
	`

	// only_imageがtrueの場合、画像添付ファイルがあるyweetのみを取得
	if onlyImage {
		baseQuery += `
		WHERE EXISTS (
			SELECT 1 FROM image_attachment ia WHERE ia.yweet_id = y.id
		)
		`
	}

	// 作成日時の降順でソート、ページネーション
	baseQuery += `
		ORDER BY y.created_at DESC
		LIMIT ? OFFSET ?
	`

	var yweetDataList []*usecasequery.YweetDataDTO
	err := y.db.SelectContext(ctx, &yweetDataList, baseQuery, limit, offset)
	if err != nil {
		return nil, err
	}

	// 各yweetの画像添付ファイルを取得
	for _, yweetData := range yweetDataList {
		var attachments []usecasequery.ImageAttachmentDataDTO
		err = y.db.SelectContext(ctx, &attachments,
			`SELECT id, image_id, type, url, description, created_at FROM image_attachment WHERE yweet_id = ?`,
			yweetData.ID,
		)
		if err != nil {
			return nil, err
		}

		yweetData.ImageAttachments = attachments
	}

	return yweetDataList, nil
}
