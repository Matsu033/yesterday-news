package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"yesterday-news/backend/model"
	"yesterday-news/backend/repository"
	"yesterday-news/backend/service"
)

const newsLimit = 10

// NewsHandlerはニュース関連のHTTP処理を担当します。
type NewsHandler struct {
	newsRepository *repository.NewsRepository
	newsService    *service.NewsService
}

// NewNewsHandlerはNewsHandlerを作成します。
func NewNewsHandler(
	newsRepository *repository.NewsRepository,
	newsService *service.NewsService,
) *NewsHandler {
	return &NewsHandler{
		newsRepository: newsRepository,
		newsService:    newsService,
	}
}

// GetNewsはデータベースに保存されているニュース一覧を返します。
func (newsHandler *NewsHandler) GetNews(
	responseWriter http.ResponseWriter,
	request *http.Request,
) {
	if request.Method != http.MethodGet {
		http.Error(
			responseWriter,
			"GETメソッドのみ使用できます",
			http.StatusMethodNotAllowed,
		)

		return
	}

	ctx, cancel := context.WithTimeout(
		request.Context(),
		10*time.Second,
	)
	defer cancel()

	newsList, findError := newsHandler.newsRepository.FindAll(
		ctx,
		newsLimit,
	)

	if findError != nil {
		log.Printf(
			"ニュース一覧の取得に失敗しました: %v",
			findError,
		)

		http.Error(
			responseWriter,
			"ニュース一覧の取得に失敗しました",
			http.StatusInternalServerError,
		)

		return
	}

	writeJSON(
		responseWriter,
		http.StatusOK,
		newsList,
	)
}

// RefreshNewsはニュースを再取得し、データベースを更新します。
func (newsHandler *NewsHandler) RefreshNews(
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

	ctx, cancel := context.WithTimeout(
		request.Context(),
		60*time.Second,
	)
	defer cancel()

	newsList, refreshError := newsHandler.RefreshDatabase(
		ctx,
	)

	if refreshError != nil {
		log.Printf(
			"ニュースの手動更新に失敗しました: %v",
			refreshError,
		)

		http.Error(
			responseWriter,
			"ニュースの更新に失敗しました",
			http.StatusInternalServerError,
		)

		return
	}

	writeJSON(
		responseWriter,
		http.StatusOK,
		newsList,
	)
}

// RefreshDatabaseはRSSからニュースを取得し、
// データベース内のニュースを入れ替えます。
//
// HTTPリクエストだけでなく、毎朝5時の自動更新からも使用します。
func (newsHandler *NewsHandler) RefreshDatabase(
	ctx context.Context,
) ([]model.News, error) {
	newsList, createError := newsHandler.newsService.CreateNewsList(
		ctx,
	)

	if createError != nil {
		return nil, fmt.Errorf(
			"ニュースの作成に失敗しました: %w",
			createError,
		)
	}

	if len(newsList) == 0 {
		return nil, fmt.Errorf(
			"更新対象のニュースがありません",
		)
	}

	replaceError := newsHandler.newsRepository.ReplaceAll(
		ctx,
		newsList,
	)

	if replaceError != nil {
		return nil, fmt.Errorf(
			"ニュースの保存に失敗しました: %w",
			replaceError,
		)
	}

	savedNewsList, findError := newsHandler.newsRepository.FindAll(
		ctx,
		newsLimit,
	)

	if findError != nil {
		return nil, fmt.Errorf(
			"更新後のニュース取得に失敗しました: %w",
			findError,
		)
	}

	return savedNewsList, nil
}

// writeJSONは指定されたデータをJSON形式で返します。
func writeJSON(
	responseWriter http.ResponseWriter,
	statusCode int,
	value any,
) {
	responseWriter.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	responseWriter.WriteHeader(
		statusCode,
	)

	encodeError := json.NewEncoder(
		responseWriter,
	).Encode(
		value,
	)

	if encodeError != nil {
		log.Printf(
			"JSONの送信に失敗しました: %v",
			encodeError,
		)
	}
}
