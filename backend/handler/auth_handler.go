package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"yesterday-news/backend/repository"
	"yesterday-news/backend/service"
)

// AuthHandlerはユーザー登録・ログインなどの認証処理を担当します。
type AuthHandler struct {
	userRepository      *repository.UserRepository
	masterKeyRepository *repository.MasterKeyRepository
}

// NewAuthHandlerはAuthHandlerを作成します。
func NewAuthHandler(
	userRepository *repository.UserRepository,
	masterKeyRepository *repository.MasterKeyRepository,
) *AuthHandler {
	return &AuthHandler{
		userRepository:      userRepository,
		masterKeyRepository: masterKeyRepository,
	}
}

type registerRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	MasterKey string `json:"masterKey"`
}

type registerResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Message  string `json:"message"`
}

type logoutResponse struct {
	Message string `json:"message"`
}

type deleteMeResponse struct {
	Message string `json:"message"`
}

// RegisterはMaster Keyを確認して新しいユーザーを登録します。
func (authHandler *AuthHandler) Register(
	responseWriter http.ResponseWriter,
	request *http.Request,
) {
	if request.Method != http.MethodPost {
		http.Error(
			responseWriter,
			"POSTメソッドのみ使用できます",
			http.StatusMethodNotAllowed,
		)

		return
	}

	var input registerRequest

	decodeError := json.NewDecoder(
		request.Body,
	).Decode(
		&input,
	)

	if decodeError != nil {
		http.Error(
			responseWriter,
			"リクエストの形式が正しくありません",
			http.StatusBadRequest,
		)

		return
	}

	input.Username = strings.TrimSpace(
		input.Username,
	)

	input.Password = strings.TrimSpace(
		input.Password,
	)

	input.MasterKey = strings.TrimSpace(
		input.MasterKey,
	)

	if input.Username == "" ||
		input.Password == "" ||
		input.MasterKey == "" {

		http.Error(
			responseWriter,
			"ユーザー名、パスワード、Master Keyを入力してください",
			http.StatusBadRequest,
		)

		return
	}

	if len(input.Username) < 3 ||
		len(input.Username) > 50 {

		http.Error(
			responseWriter,
			"ユーザー名は3文字以上50文字以下にしてください",
			http.StatusBadRequest,
		)

		return
	}

	if len(input.Password) < 8 {
		http.Error(
			responseWriter,
			"パスワードは8文字以上にしてください",
			http.StatusBadRequest,
		)

		return
	}

	ctx, cancel := context.WithTimeout(
		request.Context(),
		10*time.Second,
	)
	defer cancel()

	savedMasterKeyHash, masterKeyError :=
		authHandler.masterKeyRepository.FindLatestHash(
			ctx,
		)

	if masterKeyError != nil {
		log.Printf(
			"Master Keyの取得に失敗しました: %v",
			masterKeyError,
		)

		http.Error(
			responseWriter,
			"ユーザー登録を実行できません",
			http.StatusInternalServerError,
		)

		return
	}

	if !service.IsPasswordCorrect(
		input.MasterKey,
		savedMasterKeyHash,
	) {
		http.Error(
			responseWriter,
			"Master Keyが正しくありません",
			http.StatusUnauthorized,
		)

		return
	}

	exists, existsError :=
		authHandler.userRepository.ExistsByUsername(
			ctx,
			input.Username,
		)

	if existsError != nil {
		log.Printf(
			"ユーザー名の重複確認に失敗しました: %v",
			existsError,
		)

		http.Error(
			responseWriter,
			"ユーザー登録に失敗しました",
			http.StatusInternalServerError,
		)

		return
	}

	if exists {
		http.Error(
			responseWriter,
			"そのユーザー名は既に使用されています",
			http.StatusConflict,
		)

		return
	}

	passwordHash, hashError :=
		service.HashPassword(
			input.Password,
		)

	if hashError != nil {
		log.Printf(
			"パスワードのハッシュ化に失敗しました: %v",
			hashError,
		)

		http.Error(
			responseWriter,
			"ユーザー登録に失敗しました",
			http.StatusInternalServerError,
		)

		return
	}

	user, createError :=
		authHandler.userRepository.Create(
			ctx,
			input.Username,
			passwordHash,
		)

	if createError != nil {
		log.Printf(
			"ユーザー登録に失敗しました: %v",
			createError,
		)

		http.Error(
			responseWriter,
			"ユーザー登録に失敗しました",
			http.StatusInternalServerError,
		)

		return
	}

	writeJSON(
		responseWriter,
		http.StatusCreated,
		registerResponse{
			ID:       user.ID,
			Username: user.Username,
		},
	)
}

// Loginはユーザー名とパスワードを確認します。
func (authHandler *AuthHandler) Login(
	responseWriter http.ResponseWriter,
	request *http.Request,
) {
	if request.Method != http.MethodPost {
		http.Error(
			responseWriter,
			"POSTメソッドのみ使用できます",
			http.StatusMethodNotAllowed,
		)

		return
	}

	var input loginRequest

	decodeError := json.NewDecoder(
		request.Body,
	).Decode(
		&input,
	)

	if decodeError != nil {
		http.Error(
			responseWriter,
			"リクエストの形式が正しくありません",
			http.StatusBadRequest,
		)

		return
	}

	input.Username = strings.TrimSpace(
		input.Username,
	)

	input.Password = strings.TrimSpace(
		input.Password,
	)

	if input.Username == "" ||
		input.Password == "" {

		http.Error(
			responseWriter,
			"ユーザー名とパスワードを入力してください",
			http.StatusBadRequest,
		)

		return
	}

	ctx, cancel := context.WithTimeout(
		request.Context(),
		10*time.Second,
	)
	defer cancel()

	user, findError :=
		authHandler.userRepository.FindByUsername(
			ctx,
			input.Username,
		)

	if findError != nil {
		log.Printf(
			"ログイン時のユーザー取得に失敗しました: %v",
			findError,
		)

		http.Error(
			responseWriter,
			"ログインに失敗しました",
			http.StatusInternalServerError,
		)

		return
	}

	if user == nil {
		http.Error(
			responseWriter,
			"ユーザー名またはパスワードが正しくありません",
			http.StatusUnauthorized,
		)

		return
	}

	if !service.IsPasswordCorrect(
		input.Password,
		user.PasswordHash,
	) {
		http.Error(
			responseWriter,
			"ユーザー名またはパスワードが正しくありません",
			http.StatusUnauthorized,
		)

		return
	}

	tokenString, tokenError := service.GenerateToken(
		user.ID,
		user.Username,
	)

	if tokenError != nil {
		log.Printf(
			"JWTの発行に失敗しました: %v",
			tokenError,
		)

		http.Error(
			responseWriter,
			"ログインに失敗しました",
			http.StatusInternalServerError,
		)

		return
	}

	setAuthCookie(
		responseWriter,
		tokenString,
	)

	writeJSON(
		responseWriter,
		http.StatusOK,
		loginResponse{
			ID:       user.ID,
			Username: user.Username,
			Message:  "ログインに成功しました",
		},
	)
}

// Logoutはauth_token Cookieを削除します。
func (authHandler *AuthHandler) Logout(
	responseWriter http.ResponseWriter,
	request *http.Request,
) {
	if request.Method != http.MethodPost {
		http.Error(
			responseWriter,
			"POSTメソッドのみ使用できます",
			http.StatusMethodNotAllowed,
		)

		return
	}

	clearAuthCookie(
		responseWriter,
	)

	writeJSON(
		responseWriter,
		http.StatusOK,
		logoutResponse{
			Message: "ログアウトしました",
		},
	)
}

// DeleteMeはログイン中のユーザー自身を削除します。
func (authHandler *AuthHandler) DeleteMe(
	responseWriter http.ResponseWriter,
	request *http.Request,
) {
	if request.Method != http.MethodDelete {
		http.Error(
			responseWriter,
			"DELETEメソッドのみ使用できます",
			http.StatusMethodNotAllowed,
		)

		return
	}

	authUser, authUserError := GetAuthUser(
		request,
	)

	if authUserError != nil {
		log.Printf(
			"ログイン中ユーザーの取得に失敗しました: %v",
			authUserError,
		)

		http.Error(
			responseWriter,
			"認証情報を取得できません",
			http.StatusUnauthorized,
		)

		return
	}

	ctx, cancel := context.WithTimeout(
		request.Context(),
		10*time.Second,
	)
	defer cancel()

	deleteError := authHandler.userRepository.DeleteByID(
		ctx,
		authUser.ID,
	)

	if deleteError != nil {
		log.Printf(
			"ユーザー削除に失敗しました: user_id=%d: %v",
			authUser.ID,
			deleteError,
		)

		http.Error(
			responseWriter,
			"アカウントの削除に失敗しました",
			http.StatusInternalServerError,
		)

		return
	}

	clearAuthCookie(
		responseWriter,
	)

	writeJSON(
		responseWriter,
		http.StatusOK,
		deleteMeResponse{
			Message: "アカウントを削除しました",
		},
	)
}

// setAuthCookieはJWTをHttpOnly Cookieに保存します。
func setAuthCookie(
	responseWriter http.ResponseWriter,
	tokenString string,
) {
	http.SetCookie(
		responseWriter,
		&http.Cookie{
			Name:     "auth_token",
			Value:    tokenString,
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   60 * 60 * 24,
		},
	)
}

// clearAuthCookieはauth_token Cookieを削除します。
func clearAuthCookie(
	responseWriter http.ResponseWriter,
) {
	http.SetCookie(
		responseWriter,
		&http.Cookie{
			Name:     "auth_token",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
			Expires:  time.Unix(0, 0),
		},
	)
}
