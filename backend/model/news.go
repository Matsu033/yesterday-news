package model

import "time"

// Newsは1件のニュースを表します。
type News struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	Category    string    `json:"category"`
	Source      string    `json:"source"`
	PublishedAt time.Time `json:"publishedAt"`
	ImageURL    string    `json:"imageUrl"`
	ArticleURL  string    `json:"articleUrl"`
}

// NewsListResponseはGET /api/newsのレスポンスです。
type NewsListResponse struct {
	News []News `json:"news"`
}

// RefreshNewsRequestはPOST /api/news/refreshで受け取るリクエストです。
type RefreshNewsRequest struct {
	News []News `json:"news"`
}
