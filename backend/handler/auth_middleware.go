package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"yesterday-news/backend/repository"
	"yesterday-news/backend/service"
)

type contextKey string

const userContextKey contextKey = "user"

type AuthUser struct {
	ID       int64
	Username string
}

func AuthMiddleware(
	userRepository *repository.UserRepository,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(
		func(
			responseWriter http.ResponseWriter,
			request *http.Request,
		) {
			cookie, cookieError := request.Cookie(
				"auth_token",
			)

			if cookieError != nil {
				http.Error(
					responseWriter,
					"ログインが必要です",
					http.StatusUnauthorized,
				)

				return
			}

			claims, tokenError := service.ValidateToken(
				cookie.Value,
			)

			if tokenError != nil {
				http.Error(
					responseWriter,
					"認証情報が無効です",
					http.StatusUnauthorized,
				)

				return
			}

			ctx, cancel := context.WithTimeout(
				request.Context(),
				5*time.Second,
			)
			defer cancel()

			user, findError := userRepository.FindByID(
				ctx,
				claims.UserID,
			)

			if findError != nil {
				log.Printf(
					"認証時のユーザー取得に失敗しました: %v",
					findError,
				)

				http.Error(
					responseWriter,
					"認証処理に失敗しました",
					http.StatusInternalServerError,
				)

				return
			}

			if user == nil {
				http.Error(
					responseWriter,
					"認証情報が無効です",
					http.StatusUnauthorized,
				)

				return
			}

			authUser := AuthUser{
				ID:       user.ID,
				Username: user.Username,
			}

			requestContext := context.WithValue(
				request.Context(),
				userContextKey,
				authUser,
			)

			next.ServeHTTP(
				responseWriter,
				request.WithContext(
					requestContext,
				),
			)
		},
	)
}

// GetAuthUserはリクエストのContextから
// ログイン中のユーザー情報を取得します。
func GetAuthUser(
	request *http.Request,
) (AuthUser, error) {
	authUser, ok := request.Context().Value(
		userContextKey,
	).(AuthUser)

	if !ok {
		return AuthUser{}, errors.New(
			"認証済みユーザーを取得できません",
		)
	}

	return authUser, nil
}
