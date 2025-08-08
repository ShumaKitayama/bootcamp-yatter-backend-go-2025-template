package timeline

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"
	authmiddleware "yatter-backend-go/app/ui/api/middleware"
	ui_errors "yatter-backend-go/app/ui/api/pkg/errors"
	"yatter-backend-go/app/usecase/query"
	"yatter-backend-go/app/usecase/timeline"
	"yatter-backend-go/pkg/errors"
)

// テストしやすいように、ハンドラーのインターフェースを定義
type Handler interface {
	GetHomeTimeline(w http.ResponseWriter, r *http.Request)
}

func NewTimelineHandler(getTimelineUseCase timeline.GetTimelineUseCase, userQueryService query.UserQueryService) Handler {
	return &timelineHandlerImpl{
		getTimelineUseCase: getTimelineUseCase,
		userQueryService:   userQueryService,
	}
}

var _ Handler = (*timelineHandlerImpl)(nil)

type timelineHandlerImpl struct {
	getTimelineUseCase timeline.GetTimelineUseCase
	userQueryService   query.UserQueryService
}

// GetHomeTimeline: ホームタイムライン取得
func (h *timelineHandlerImpl) GetHomeTimeline(w http.ResponseWriter, r *http.Request) {
	slog.Info("GetHomeTimeline handler called")

	ctx := r.Context()

	// 認証されたユーザーを取得
	username, err := authmiddleware.GetAuthenticatedUsername(ctx)
	if err != nil {
		slog.Error("Failed to get authenticated user", "error", err)
		ui_errors.Handle(w, err)
		return
	}
	slog.Info("Authenticated user", "username", username)

	// クエリパラメータを取得
	onlyImageParam := r.URL.Query().Get("only_image")
	offsetParam := r.URL.Query().Get("offset")
	limitParam := r.URL.Query().Get("limit")

	// パラメータをログ出力
	slog.Info("Query parameters", "only_image", onlyImageParam, "offset", offsetParam, "limit", limitParam)

	// only_imageパラメータを解析
	onlyImage := false
	if onlyImageParam != "" {
		onlyImage, err = strconv.ParseBool(onlyImageParam)
		if err != nil {
			slog.Error("Invalid only_image parameter", "value", onlyImageParam, "error", err)
			ui_errors.Handle(w, errors.ErrBadRequest.WithDevMessage("Invalid only_image parameter"))
			return
		}
	}

	// offsetパラメータを解析
	offset := 0
	if offsetParam != "" {
		offset, err = strconv.Atoi(offsetParam)
		if err != nil || offset < 0 {
			slog.Error("Invalid offset parameter", "value", offsetParam, "error", err)
			ui_errors.Handle(w, errors.ErrBadRequest.WithDevMessage("Invalid offset parameter"))
			return
		}
	}

	// limitパラメータを解析（デフォルト40、最大80）
	limit := 40
	if limitParam != "" {
		limit, err = strconv.Atoi(limitParam)
		if err != nil || limit < 1 || limit > 80 {
			slog.Error("Invalid limit parameter", "value", limitParam, "error", err)
			ui_errors.Handle(w, errors.ErrBadRequest.WithDevMessage("Invalid limit parameter (1-80)"))
			return
		}
	}

	slog.Info("Parsed parameters", "only_image", onlyImage, "offset", offset, "limit", limit)

	// 認証されたユーザーの情報を取得
	user, err := h.userQueryService.GetSingleUserByUsername(ctx, username)
	if err != nil {
		slog.Error("Failed to get user", "username", username, "error", err)
		ui_errors.Handle(w, errors.ErrNotFound.WithDevMessage("User not found"))
		return
	}

	// タイムラインのyweetsを取得
	yweets, err := h.getTimelineUseCase.GetHomeTimeline(ctx, user.ID, onlyImage, offset, limit)
	if err != nil {
		slog.Error("Failed to get timeline", "error", err)
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage("Failed to get timeline"))
		return
	}

	// レスポンス形式に変換
	var timeline []TimelineYweetResponse
	for _, yweet := range yweets {
		// ユーザー情報を取得（各yweetの投稿者）
		yweetUser, err := h.userQueryService.GetSingleUserByID(ctx, yweet.AccountID())
		if err != nil {
			slog.Error("Failed to get yweet user", "userID", yweet.AccountID(), "error", err)
			continue
		}

		// 画像添付ファイルを変換
		var imageAttachments []TimelineAttachmentResponse
		for _, attachment := range yweet.ImageAttachments() {
			imageAttachments = append(imageAttachments, TimelineAttachmentResponse{
				ID:          attachment.ID(),
				Type:        attachment.Type(),
				URL:         attachment.URL(),
				Description: attachment.Description(),
			})
		}

		// TimelineYweetResponseを作成
		timelineYweet := TimelineYweetResponse{
			ID: yweet.ID(),
			User: TimelineUserResponse{
				ID:             yweetUser.ID,
				Username:       yweetUser.Username,
				DisplayName:    getStringOrDefault(yweetUser.DisplayName, yweetUser.Username),
				CreatedAt:      yweetUser.CreatedAt.Format(time.RFC3339),
				FollowersCount: 0,
				FollowingCount: 0,
				Note:           getStringOrDefault(yweetUser.Note, ""),
				Avatar:         getStringOrDefault(yweetUser.Avatar, ""),
				Header:         getStringOrDefault(yweetUser.Header, ""),
			},
			Content:          yweet.Content(),
			CreatedAt:        yweet.CreatedAt().Format(time.RFC3339),
			ImageAttachments: imageAttachments,
		}

		timeline = append(timeline, timelineYweet)
	}

	slog.Info("Timeline response prepared", "count", len(timeline))

	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(timeline); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}

// getStringOrDefault は文字列ポインタの値を取得し、nilの場合はデフォルト値を返す
func getStringOrDefault(ptr *string, defaultValue string) string {
	if ptr == nil {
		return defaultValue
	}
	return *ptr
}
