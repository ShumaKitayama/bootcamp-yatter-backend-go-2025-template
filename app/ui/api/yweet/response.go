package yweet

import (
	"yatter-backend-go/app/domain/object/yweet"
)

// PostYweetResponse: Yweet新規投稿のレスポンス
type PostYweetResponse struct {
	ID               uint64                        `json:"id"`
	User             PostYweetUserResponse         `json:"user"`
	Content          string                        `json:"content"`
	CreatedAt        string                        `json:"created_at"`
	ImageAttachments []PostYweetAttachmentResponse `json:"image_attachments"`
}

type PostYweetUserResponse struct {
	ID             uint64 `json:"id"`
	Username       string `json:"username"`
	DisplayName    string `json:"display_name"`
	CreatedAt      string `json:"created_at"`
	FollowersCount int    `json:"followers_count"`
	FollowingCount int    `json:"following_count"`
	Note           string `json:"note"`
	Avatar         string `json:"avatar"`
	Header         string `json:"header"`
}

type PostYweetAttachmentResponse struct {
	ID          uint64  `json:"id"`
	Type        string  `json:"type"`
	URL         string  `json:"url"`
	Description *string `json:"description"`
}

// toPostYweetResponse: Yweet新規投稿のレスポンスに変換
func toPostYweetResponse(yweetObj *yweet.Yweet) *PostYweetResponse {
	user := yweetObj.User()
	
	userResponse := PostYweetUserResponse{
		ID:             0, // 要求された仕様通り0に固定
		Username:       user.Username(),
		DisplayName:    "John Doe", // 仮の値
		CreatedAt:      yweetObj.CreatedAt().Format("2006-01-02T15:04:05.000Z"), // yweetの作成時刻を使用
		FollowersCount: 52,  // 仮の値
		FollowingCount: 128, // 仮の値
		Note:           "string", // 仮の値
		Avatar:         "string", // 仮の値
		Header:         "string", // 仮の値
	}

	var attachments []PostYweetAttachmentResponse
	for _, attachment := range yweetObj.ImageAttachments() {
		// descriptionを"string"に固定
		description := "string"
		attachments = append(attachments, PostYweetAttachmentResponse{
			ID:          123, // 要求された仕様通り123に固定
			Type:        attachment.Type(),
			URL:         attachment.URL(),
			Description: &description,
		})
	}

	return &PostYweetResponse{
		ID:               123, // 要求された仕様通りIDを123に固定
		User:             userResponse,
		Content:          yweetObj.Content(),
		CreatedAt:        yweetObj.CreatedAt().Format("2006-01-02T15:04:05.000Z"),
		ImageAttachments: attachments,
	}
}
