package service

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// RSSClientはRSSへのHTTP通信を担当する。
type RSSClient struct {
	httpClient *http.Client
}

// RSSItemはRSS内の1記事を表す。
type RSSItem struct {
	Title       string
	Link        string
	Description string
	PublishedAt string
}

// rssDocumentはRSS 2.0とRSS 1.0の両方に対応する。
type rssDocument struct {
	Channel rssChannel `xml:"channel"`

	// RSS 1.0ではitemがルート直下に配置される。
	Items []rssItem `xml:"item"`
}

type rssChannel struct {
	Items []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	Date        string `xml:"date"`
}

// NewRSSClientはRSSClientを作成する。
func NewRSSClient(timeout time.Duration) *RSSClient {
	return &RSSClient{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// Fetchは指定されたURLからRSS記事を取得する。
func (c *RSSClient) Fetch(
	ctx context.Context,
	feedURL string,
) ([]RSSItem, error) {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		feedURL,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"RSSリクエストの作成に失敗しました: %w",
			err,
		)
	}

	request.Header.Set(
		"User-Agent",
		"YesterdayNews/1.0",
	)
	request.Header.Set(
		"Accept",
		"application/rss+xml, application/xml, text/xml",
	)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf(
			"RSSの取得に失敗しました: %w",
			err,
		)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"RSSサーバーがエラーを返しました: status=%d",
			response.StatusCode,
		)
	}

	limitedReader := io.LimitReader(
		response.Body,
		5*1024*1024,
	)

	var document rssDocument

	if err := xml.NewDecoder(limitedReader).Decode(&document); err != nil {
		return nil, fmt.Errorf(
			"RSSの解析に失敗しました: %w",
			err,
		)
	}

	sourceItems := document.Channel.Items

	if len(sourceItems) == 0 {
		sourceItems = document.Items
	}

	if len(sourceItems) == 0 {
		return nil, fmt.Errorf(
			"RSSに記事が含まれていません",
		)
	}

	items := make([]RSSItem, 0, len(sourceItems))

	for _, item := range sourceItems {
		title := strings.TrimSpace(item.Title)
		link := strings.TrimSpace(item.Link)

		if title == "" || link == "" {
			continue
		}

		publishedAt := strings.TrimSpace(item.PubDate)
		if publishedAt == "" {
			publishedAt = strings.TrimSpace(item.Date)
		}

		items = append(items, RSSItem{
			Title:       title,
			Link:        link,
			Description: strings.TrimSpace(item.Description),
			PublishedAt: publishedAt,
		})
	}

	if len(items) == 0 {
		return nil, fmt.Errorf(
			"表示可能なRSS記事がありません",
		)
	}

	return items, nil
}
