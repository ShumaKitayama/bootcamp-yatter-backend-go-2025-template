package repository

import (
	"context"
	"yatter-backend-go/app/domain/object/yweet"
)

// Yweetのリポジトリインターフェース
type Yweet interface {
	// 指定したIDのYweetを取得する
	// Yweetが存在しない場合は nil, nil を返す
	FindByID(ctx context.Context, id uint64) (*yweet.Yweet, error)

	// Yweetを新規作成して保存する
	// 保存に成功した場合は保存したYweetを返す
	Insert(ctx context.Context, yweet *yweet.Yweet) (*yweet.Yweet, error)

	// Yweetを削除する
	DeleteByID(ctx context.Context, id uint64) error

	// 指定したアカウントIDのYweetを削除する
	DeleteByAccountID(ctx context.Context, accountID uint64, yweetID uint64) error
}
