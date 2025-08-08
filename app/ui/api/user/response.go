package user

import (
	"yatter-backend-go/app/domain/object/user"
	usercasequery "yatter-backend-go/app/usecase/query"
)

// （研修用の説明）
// ui/api/user/response.go
// ユーザーに関するエンドポイントのレスポンスを定義
// XxxResponse のような命名にする

// PostUsersResponse: ユーザー新規登録のレスポンス
type PostUsersResponse struct {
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

// toPostUsersResponse: ユーザー新規登録のレスポンスに変換
func toPostUsersResponse(user *user.User) *PostUsersResponse {
	return &PostUsersResponse{
		ID:             user.ID(),
		Username:       user.Username(),
		DisplayName:    "",
		CreatedAt:      user.CreatedAt().Format("2006-01-02T15:04:05.000Z"),
		FollowersCount: 0,
		FollowingCount: 0,
		Note:           "",
		Avatar:         "",
		Header:         "",
	}
}

type GetSingleUserByUsernameResponse struct {
	ID             uint64 `json:"id"`
	Username       string `json:"username"`
	DisplayName    string `json:"display_name"`
	CreatedAt      string `json:"created_at"`
	FollowersCount uint64 `json:"followers_count"`
	FollowingCount uint64 `json:"following_count"`
	Note           string `json:"note"`
	Avatar         string `json:"avatar"`
	Header         string `json:"header"`
}

func toGetSingleUserByUsernameResponse(userData usercasequery.UserDataDTO) *GetSingleUserByUsernameResponse {
	return &GetSingleUserByUsernameResponse{
		ID:             userData.ID,
		Username:       userData.Username,
		DisplayName:    getStringOrDefault(userData.DisplayName, userData.Username),
		CreatedAt:      userData.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
		FollowersCount: userData.FollowersCount,
		FollowingCount: userData.FollowingCount,
		Note:           getStringOrDefault(userData.Note, ""),
		Avatar:         getStringOrDefault(userData.Avatar, ""),
		Header:         getStringOrDefault(userData.Header, ""),
	}
}

func getStringOrDefault(ptr *string, defaultValue string) string {
	if ptr == nil {
		return defaultValue
	}
	return *ptr
}
