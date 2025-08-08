package middleware

import (
	"context"
	"net/http"
	"strings"
	ui_errors "yatter-backend-go/app/ui/api/pkg/errors"
	"yatter-backend-go/app/usecase/query"
	"yatter-backend-go/pkg/errors"
)

type contextKey string

const AuthenticatedUserKey contextKey = "authenticated_user"

// AuthMiddleware 認証ミドルウェア
func AuthMiddleware(authQueryService query.AuthQueryService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Authenticationヘッダーから認証情報を取得
			authHeader := r.Header.Get("Authentication")
			if authHeader == "" {
				ui_errors.Handle(w, errors.ErrUnauthorized.WithDevMessage("Authentication header is required"))
				return
			}

			// 簡単な認証実装（実際のプロジェクトではJWTやセッション管理を使用）
			// ここではusernameをそのまま使用
			username := strings.TrimSpace(authHeader)
			if username == "" {
				ui_errors.Handle(w, errors.ErrUnauthorized.WithDevMessage("Invalid authentication header"))
				return
			}

			// 認証情報をコンテキストに設定
			ctx := context.WithValue(r.Context(), AuthenticatedUserKey, username)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetAuthenticatedUsername リクエストから認証されたユーザー名を取得
func GetAuthenticatedUsername(ctx context.Context) (string, error) {
	username, ok := ctx.Value(AuthenticatedUserKey).(string)
	if !ok {
		return "", errors.ErrUnauthorized.WithDevMessage("user not authenticated")
	}
	return username, nil
}
