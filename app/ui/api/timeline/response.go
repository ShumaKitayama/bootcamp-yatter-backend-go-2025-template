package timeline

// TimelineYweetResponse: タイムライン用のYweetレスポンス
type TimelineYweetResponse struct {
	ID               uint64                        `json:"id"`
	User             TimelineUserResponse          `json:"user"`
	Content          string                        `json:"content"`
	CreatedAt        string                        `json:"created_at"`
	ImageAttachments []TimelineAttachmentResponse  `json:"image_attachments"`
}

type TimelineUserResponse struct {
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

type TimelineAttachmentResponse struct {
	ID          uint64  `json:"id"`
	Type        string  `json:"type"`
	URL         string  `json:"url"`
	Description *string `json:"description"`
}
