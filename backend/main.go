package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"yesterday-news/backend/database"
	"yesterday-news/backend/handler"
	"yesterday-news/backend/model"
	"yesterday-news/backend/repository"
	"yesterday-news/backend/service"
)

const initialNewsLimit = 10

func main() {
	databaseConnection, openError := database.Open()
	if openError != nil {
		log.Fatal(openError)
	}
	defer databaseConnection.Close()

	if schemaError := database.InitSchema(
		databaseConnection,
	); schemaError != nil {
		log.Fatal(schemaError)
	}

	feedSources := createFeedSources()

	rssClient := service.NewRSSClient(
		10 * time.Second,
	)

	newsService := service.NewNewsService(
		rssClient,
		feedSources,
	)

	newsRepository := repository.NewNewsRepository(
		databaseConnection,
	)

	userRepository := repository.NewUserRepository(
		databaseConnection,
	)

	masterKeyRepository := repository.NewMasterKeyRepository(
		databaseConnection,
	)

	if initializeError := initializeNewsDatabase(
		newsRepository,
		newsService,
	); initializeError != nil {
		log.Printf(
			"ニュースの初期化に失敗しました: %v",
			initializeError,
		)
	}

	newsHandler := handler.NewNewsHandler(
		newsRepository,
		newsService,
	)

	authHandler := handler.NewAuthHandler(
		userRepository,
		masterKeyRepository,
	)

	startDailyRefresh(
		newsHandler,
		5,
		0,
	)

	requestMultiplexer := http.NewServeMux()

	requestMultiplexer.Handle(
		"/api/news",
		handler.AuthMiddleware(
			userRepository,
			http.HandlerFunc(
				newsHandler.GetNews,
			),
		),
	)

	requestMultiplexer.Handle(
		"/api/news/refresh",
		handler.AuthMiddleware(
			userRepository,
			http.HandlerFunc(
				newsHandler.RefreshNews,
			),
		),
	)

	requestMultiplexer.HandleFunc(
		"/api/auth/register",
		authHandler.Register,
	)

	requestMultiplexer.HandleFunc(
		"/api/auth/login",
		authHandler.Login,
	)

	requestMultiplexer.HandleFunc(
		"/api/auth/logout",
		authHandler.Logout,
	)

	requestMultiplexer.Handle(
		"/api/auth/me",
		handler.AuthMiddleware(
			userRepository,
			http.HandlerFunc(
				authHandler.DeleteMe,
			),
		),
	)

	requestMultiplexer.HandleFunc(
		"/api/health",
		healthCheck,
	)

	fmt.Println(
		"Yesterday Newsを起動します",
	)

	fmt.Println(
		"ニュースを毎朝5時に自動更新します",
	)

	fmt.Printf(
		"取得するRSS数: %d\n",
		len(feedSources),
	)

	for _, feedSource := range feedSources {
		fmt.Printf(
			"- %s（%s）\n",
			feedSource.Name,
			feedSource.Category,
		)
	}

	port := getPort()

	fmt.Printf(
		"サーバーを起動しました: http://localhost:%s\n",
		port,
	)

	serverError := http.ListenAndServe(
		":"+port,
		enableCORS(requestMultiplexer),
	)

	if serverError != nil {
		log.Fatal(serverError)
	}
}

// initializeNewsDatabaseは起動時のニュースデータを準備します。
// DBに前日分のニュースがある場合はそのまま利用し、
// DBが空または古い場合はRSSから前日分を取得して更新します。
func initializeNewsDatabase(
	newsRepository *repository.NewsRepository,
	newsService *service.NewsService,
) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		90*time.Second,
	)
	defer cancel()

	savedNewsList, findError := newsRepository.FindAll(
		ctx,
		initialNewsLimit,
	)

	if findError != nil {
		return fmt.Errorf(
			"保存済みニュースの確認に失敗しました: %w",
			findError,
		)
	}

	if hasYesterdayNews(savedNewsList) {
		log.Printf(
			"データベースに前日分のニュースが%d件保存されています",
			len(savedNewsList),
		)

		log.Println(
			"起動時のニュース更新は不要です",
		)

		return nil
	}

	if len(savedNewsList) == 0 {
		log.Println(
			"データベースにニュースがないため、起動時に取得します",
		)
	} else {
		log.Println(
			"データベースのニュースが古いため、起動時に自動更新します",
		)
	}

	newsList, createError := newsService.CreateNewsList(
		ctx,
	)

	if createError != nil {
		log.Printf(
			"起動時のRSS取得に失敗しました: %v",
			createError,
		)

		if len(savedNewsList) > 0 {
			log.Println(
				"既存のニュースをそのまま保持します",
			)

			return nil
		}

		newsList = createFallbackNews()
	}

	if len(newsList) == 0 {
		log.Println(
			"前日のニュースが見つかりませんでした",
		)

		if len(savedNewsList) > 0 {
			log.Println(
				"既存のニュースをそのまま保持します",
			)

			return nil
		}

		newsList = createNoNewsFallback()
	}

	replaceError := newsRepository.ReplaceAll(
		ctx,
		newsList,
	)

	if replaceError != nil {
		return fmt.Errorf(
			"初期ニュースの保存に失敗しました: %w",
			replaceError,
		)
	}

	log.Printf(
		"起動時にニュースを%d件データベースへ保存しました",
		len(newsList),
	)

	return nil
}

// hasYesterdayNewsはニュース一覧の中に
// 日本時間で前日分の記事が存在するか確認します。
func hasYesterdayNews(
	newsList []model.News,
) bool {
	if len(newsList) == 0 {
		return false
	}

	location := japanLocation()

	now := time.Now().In(
		location,
	)

	todayStart := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		0,
		0,
		0,
		0,
		location,
	)

	yesterdayStart := todayStart.AddDate(
		0,
		0,
		-1,
	)

	for _, news := range newsList {
		publishedAt := news.PublishedAt.In(
			location,
		)

		if !publishedAt.Before(yesterdayStart) &&
			publishedAt.Before(todayStart) {
			return true
		}
	}

	return false
}

// createFeedSourcesは取得対象のGoogleニュースRSSを作成します。
func createFeedSources() []service.FeedSource {
	const query = "?hl=ja&gl=JP&ceid=JP:ja"

	return []service.FeedSource{
		{
			Name:     "Googleニュース",
			Category: "主要",
			URL: "https://news.google.com/rss" +
				query,
			Priority: 1,
		},
		{
			Name:     "Googleニュース 国内",
			Category: "国内",
			URL: "https://news.google.com/rss/headlines/section/topic/NATION" +
				query,
			Priority: 10,
		},
		{
			Name:     "Googleニュース ビジネス",
			Category: "ビジネス",
			URL: "https://news.google.com/rss/headlines/section/topic/BUSINESS" +
				query,
			Priority: 10,
		},
		{
			Name:     "Googleニュース テクノロジー",
			Category: "テクノロジー",
			URL: "https://news.google.com/rss/headlines/section/topic/TECHNOLOGY" +
				query,
			Priority: 10,
		},
		{
			Name:     "Googleニュース エンタメ",
			Category: "エンタメ",
			URL: "https://news.google.com/rss/headlines/section/topic/ENTERTAINMENT" +
				query,
			Priority: 10,
		},
		{
			Name:     "Googleニュース スポーツ",
			Category: "スポーツ",
			URL: "https://news.google.com/rss/headlines/section/topic/SPORTS" +
				query,
			Priority: 10,
		},
	}
}

// createFallbackNewsはRSS取得失敗時の表示内容を作成します。
func createFallbackNews() []model.News {
	currentTime := time.Now().In(
		japanLocation(),
	)

	return []model.News{
		{
			Title: "ニュースを取得できませんでした",
			Summary: "外部RSSへの接続に失敗しました。" +
				"しばらくしてから更新してください。",
			Category:    "お知らせ",
			Source:      "Yesterday News",
			PublishedAt: currentTime,
			ImageURL:    "",
			ArticleURL:  "",
		},
	}
}

// createNoNewsFallbackは対象ニュースが0件だった場合の表示内容を作成します。
func createNoNewsFallback() []model.News {
	currentTime := time.Now().In(
		japanLocation(),
	)

	return []model.News{
		{
			Title:       "前日のニュースが見つかりませんでした",
			Summary:     "取得したRSS内に、対象となる前日の記事がありませんでした。",
			Category:    "お知らせ",
			Source:      "Yesterday News",
			PublishedAt: currentTime,
			ImageURL:    "",
			ArticleURL:  "",
		},
	}
}

// startDailyRefreshは指定時刻にニュースを自動更新します。
func startDailyRefresh(
	newsHandler *handler.NewsHandler,
	hour int,
	minute int,
) {
	go func() {
		for {
			currentTime := time.Now().In(
				japanLocation(),
			)

			nextRefreshTime := calculateNextRefreshTime(
				currentTime,
				hour,
				minute,
			)

			fmt.Printf(
				"次回のニュース更新時刻: %s\n",
				nextRefreshTime.Format(
					"2006-01-02 15:04:05",
				),
			)

			refreshTimer := time.NewTimer(
				time.Until(nextRefreshTime),
			)

			<-refreshTimer.C

			ctx, cancel := context.WithTimeout(
				context.Background(),
				90*time.Second,
			)

			newsList, refreshError :=
				newsHandler.RefreshDatabase(
					ctx,
				)

			cancel()

			if refreshError != nil {
				log.Printf(
					"ニュースの自動更新に失敗しました: %v",
					refreshError,
				)

				continue
			}

			log.Printf(
				"ニュースを自動更新しました: 記事数=%d",
				len(newsList),
			)
		}
	}()
}

// calculateNextRefreshTimeは次回の更新時刻を計算します。
func calculateNextRefreshTime(
	currentTime time.Time,
	hour int,
	minute int,
) time.Time {
	nextRefreshTime := time.Date(
		currentTime.Year(),
		currentTime.Month(),
		currentTime.Day(),
		hour,
		minute,
		0,
		0,
		japanLocation(),
	)

	if !nextRefreshTime.After(currentTime) {
		nextRefreshTime = nextRefreshTime.AddDate(
			0,
			0,
			1,
		)
	}

	return nextRefreshTime
}

// japanLocationは日本時間を返します。
func japanLocation() *time.Location {
	location, locationError := time.LoadLocation(
		"Asia/Tokyo",
	)

	if locationError != nil {
		return time.FixedZone(
			"JST",
			9*60*60,
		)
	}

	return location
}

// healthCheckはサーバーの稼働状態を返します。
func healthCheck(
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

	responseWriter.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	responseWriter.WriteHeader(
		http.StatusOK,
	)

	_, writeError := responseWriter.Write(
		[]byte(`{"status":"ok"}`),
	)

	if writeError != nil {
		log.Printf(
			"ヘルスチェックの送信に失敗しました: %v",
			writeError,
		)
	}
}

// enableCORSはフロントエンドからのアクセスを許可します。
func enableCORS(
	next http.Handler,
) http.Handler {
	allowedOrigin := os.Getenv(
		"FRONTEND_URL",
	)

	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:3000"
	}

	return http.HandlerFunc(func(
		responseWriter http.ResponseWriter,
		request *http.Request,
	) {
		responseWriter.Header().Set(
			"Access-Control-Allow-Origin",
			allowedOrigin,
		)

		responseWriter.Header().Set(
			"Access-Control-Allow-Credentials",
			"true",
		)

		responseWriter.Header().Set(
			"Access-Control-Allow-Methods",
			"GET, POST, DELETE, OPTIONS",
		)

		responseWriter.Header().Set(
			"Access-Control-Allow-Headers",
			"Content-Type, X-Master-Key",
		)

		if request.Method == http.MethodOptions {
			responseWriter.WriteHeader(
				http.StatusNoContent,
			)

			return
		}

		next.ServeHTTP(
			responseWriter,
			request,
		)
	})
}

// getPortは環境変数からポート番号を取得します。
func getPort() string {
	port := os.Getenv(
		"PORT",
	)

	if port == "" {
		return "8080"
	}

	return port
}
