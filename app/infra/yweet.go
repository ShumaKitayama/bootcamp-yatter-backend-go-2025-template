package infra

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"yatter-backend-go/app/domain/object/user"
	"yatter-backend-go/app/domain/object/yweet"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/infra/transaction"
)

var _ repository.Yweet = (*YweetRepoImpl)(nil)

type YweetRepoImpl struct{}

func NewYweetRepository() *YweetRepoImpl {
	return &YweetRepoImpl{}
}

// yweetDTO: Yweet用のデータ詰め替え構造体
type yweetDTO struct {
	ID        uint64    `db:"id"`
	AccountID uint64    `db:"account_id"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"created_at"`
}

// imageAttachmentDTO: ImageAttachment用のデータ詰め替え構造体
type imageAttachmentDTO struct {
	ID          uint64     `db:"id"`
	YweetID     uint64     `db:"yweet_id"`
	ImageID     uint64     `db:"image_id"`
	Type        string     `db:"type"`
	URL         string     `db:"url"`
	Description *string    `db:"description"`
	CreatedAt   time.Time  `db:"created_at"`
}

// userWithYweetDTO: Yweetと一緒に取得するUser情報用のDTO
type userWithYweetDTO struct {
	ID          uint64     `db:"id"`
	Username    string     `db:"username"`
	DisplayName *string    `db:"display_name"`
	Avatar      *string    `db:"avatar"`
	Header      *string    `db:"header"`
	Note        *string    `db:"note"`
	CreatedAt   time.Time  `db:"created_at"`
}

func (yr *YweetRepoImpl) FindByID(ctx context.Context, id uint64) (*yweet.Yweet, error) {
	tx, err := transaction.FetchTransaction(ctx)
	if err != nil {
		return nil, err
	}

	// Yweetの基本情報を取得
	var dbYweet yweetDTO
	err = tx.GetContext(ctx, &dbYweet, `SELECT id, account_id, content, created_at FROM yweet WHERE id = ?`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	// Yweetのオーナーユーザー情報を取得
	var dbUser userWithYweetDTO
	err = tx.GetContext(ctx, &dbUser, 
		`SELECT id, username, display_name, avatar, header, note, created_at 
		 FROM user WHERE id = ?`, dbYweet.AccountID)
	if err != nil {
		return nil, err
	}

	// 画像添付情報を取得
	var dbAttachments []imageAttachmentDTO
	err = tx.SelectContext(ctx, &dbAttachments, 
		`SELECT id, yweet_id, image_id, type, url, description, created_at 
		 FROM image_attachment WHERE yweet_id = ?`, id)
	if err != nil {
		return nil, err
	}

	// Yweetオブジェクトを再構築
	yweetObj, err := yweet.ReconstructYweet(dbYweet.ID, dbYweet.AccountID, dbYweet.Content, dbYweet.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Userオブジェクトを再構築（パスワードハッシュは空文字で構築）
	userObj, err := user.ReconstructUser(dbUser.ID, dbUser.Username, "dummy", dbUser.CreatedAt)
	if err != nil {
		return nil, err
	}

	err = yweetObj.SetUser(userObj)
	if err != nil {
		return nil, err
	}

	// ImageAttachmentオブジェクトを再構築
	var attachments []*yweet.ImageAttachment
	for _, dbAttachment := range dbAttachments {
		attachment, err := yweet.ReconstructImageAttachment(
			dbAttachment.ID,
			dbAttachment.ImageID,
			dbAttachment.YweetID,
			dbAttachment.Type,
			dbAttachment.URL,
			dbAttachment.Description,
			dbAttachment.CreatedAt,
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

	return yweetObj, nil
}

func (yr *YweetRepoImpl) Insert(ctx context.Context, yweetObj *yweet.Yweet) (*yweet.Yweet, error) {
	tx, err := transaction.FetchTransaction(ctx)
	if err != nil {
		return nil, err
	}

	// Yweetをinsert
	insertResult, err := tx.ExecContext(
		ctx,
		`INSERT INTO yweet (account_id, content) VALUES (?, ?)`,
		yweetObj.AccountID(),
		yweetObj.Content(),
	)
	if err != nil {
		return nil, err
	}

	yweetID, err := insertResult.LastInsertId()
	if err != nil {
		return nil, err
	}

	// 画像添付情報をinsert
	for _, attachment := range yweetObj.ImageAttachments() {
		_, err := tx.ExecContext(
			ctx,
			`INSERT INTO image_attachment (yweet_id, image_id, type, url, description) VALUES (?, ?, ?, ?, ?)`,
			yweetID,
			attachment.ImageID(),
			attachment.Type(),
			attachment.URL(),
			attachment.Description(),
		)
		if err != nil {
			return nil, err
		}
	}

	// 挿入されたYweetを取得して返す
	return yr.FindByID(ctx, uint64(yweetID))
}

func (yr *YweetRepoImpl) DeleteByID(ctx context.Context, id uint64) error {
	tx, err := transaction.FetchTransaction(ctx)
	if err != nil {
		return err
	}

	// 画像添付を削除（外部キー制約で自動削除される場合もあるが、明示的に削除）
	_, err = tx.ExecContext(ctx, `DELETE FROM image_attachment WHERE yweet_id = ?`, id)
	if err != nil {
		return err
	}

	// Yweetを削除
	result, err := tx.ExecContext(ctx, `DELETE FROM yweet WHERE id = ?`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("yweet with id %d not found", id)
	}

	return nil
}

func (yr *YweetRepoImpl) DeleteByAccountID(ctx context.Context, accountID uint64, yweetID uint64) error {
	tx, err := transaction.FetchTransaction(ctx)
	if err != nil {
		return err
	}

	// 指定したアカウントが所有するYweetのみ削除
	result, err := tx.ExecContext(ctx, `DELETE FROM yweet WHERE id = ? AND account_id = ?`, yweetID, accountID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("yweet with id %d not found for account %d", yweetID, accountID)
	}

	return nil
}
