package yweet

// PostYweetRequest: Yweet新規投稿のリクエスト
type PostYweetRequest struct {
	Yweet  string                       `json:"yweet"`
	Images []PostYweetImageAttachment `json:"images"`
}

type PostYweetImageAttachment struct {
	ImageID     uint64 `json:"image_id"`
	Description string `json:"description"`
}
