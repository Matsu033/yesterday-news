package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const maximumHTMLSize int64 = 2 * 1024 * 1024

// OGPClientは記事ページからOGP情報を取得します。
type OGPClient struct {
	httpClient *http.Client
}

// NewOGPClientはOGPClientを作成します。
func NewOGPClient(
	timeout time.Duration,
) *OGPClient {
	return &OGPClient{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// FetchImageURLは記事ページからOGP画像URLを取得します。
// OGP画像が存在しない場合は空文字を返します。
func (ogpClient *OGPClient) FetchImageURL(
	ctx context.Context,
	articleURL string,
) (string, error) {
	articleURL = strings.TrimSpace(
		articleURL,
	)

	if articleURL == "" {
		return "", nil
	}

	parsedArticleURL, parseError := url.Parse(
		articleURL,
	)

	if parseError != nil {
		return "", fmt.Errorf(
			"記事URLの解析に失敗しました: %w",
			parseError,
		)
	}

	if parsedArticleURL.Scheme != "http" &&
		parsedArticleURL.Scheme != "https" {
		return "", fmt.Errorf(
			"対応していない記事URLです: scheme=%s",
			parsedArticleURL.Scheme,
		)
	}

	request, requestError := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		parsedArticleURL.String(),
		nil,
	)

	if requestError != nil {
		return "", fmt.Errorf(
			"記事ページのリクエスト作成に失敗しました: %w",
			requestError,
		)
	}

	request.Header.Set(
		"User-Agent",
		"Mozilla/5.0 (compatible; YesterdayNews/1.0)",
	)

	request.Header.Set(
		"Accept",
		"text/html,application/xhtml+xml",
	)

	response, responseError := ogpClient.httpClient.Do(
		request,
	)

	if responseError != nil {
		return "", fmt.Errorf(
			"記事ページの取得に失敗しました: %w",
			responseError,
		)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK ||
		response.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf(
			"記事ページがエラーを返しました: status=%d",
			response.StatusCode,
		)
	}

	contentType := response.Header.Get(
		"Content-Type",
	)

	if contentType != "" &&
		!strings.Contains(
			strings.ToLower(contentType),
			"text/html",
		) &&
		!strings.Contains(
			strings.ToLower(contentType),
			"application/xhtml+xml",
		) {
		return "", nil
	}

	limitedReader := io.LimitReader(
		response.Body,
		maximumHTMLSize,
	)

	htmlDocument, parseHTMLError := html.Parse(
		limitedReader,
	)

	if parseHTMLError != nil {
		return "", fmt.Errorf(
			"記事ページのHTML解析に失敗しました: %w",
			parseHTMLError,
		)
	}

	imageURL := findOGPImageURL(
		htmlDocument,
	)

	if imageURL == "" {
		imageURL = findTwitterImageURL(
			htmlDocument,
		)
	}

	if imageURL == "" {
		return "", nil
	}

	finalPageURL := response.Request.URL

	resolvedImageURL, resolveError := resolveImageURL(
		finalPageURL,
		imageURL,
	)

	if resolveError != nil {
		return "", fmt.Errorf(
			"画像URLの解析に失敗しました: %w",
			resolveError,
		)
	}

	return resolvedImageURL, nil
}

// findOGPImageURLはog:imageのcontent属性を探します。
func findOGPImageURL(
	htmlNode *html.Node,
) string {
	return findMetaContent(
		htmlNode,
		"property",
		[]string{
			"og:image",
			"og:image:url",
			"og:image:secure_url",
		},
	)
}

// findTwitterImageURLはTwitter Cardの画像URLを探します。
// og:imageがないサイト向けの予備処理です。
func findTwitterImageURL(
	htmlNode *html.Node,
) string {
	return findMetaContent(
		htmlNode,
		"name",
		[]string{
			"twitter:image",
			"twitter:image:src",
		},
	)
}

// findMetaContentは指定されたmetaタグのcontent属性を取得します。
func findMetaContent(
	htmlNode *html.Node,
	keyAttributeName string,
	targetValues []string,
) string {
	if htmlNode == nil {
		return ""
	}

	if htmlNode.Type == html.ElementNode &&
		strings.EqualFold(
			htmlNode.Data,
			"meta",
		) {
		var keyAttributeValue string
		var contentAttributeValue string

		for _, attribute := range htmlNode.Attr {
			switch {
			case strings.EqualFold(
				attribute.Key,
				keyAttributeName,
			):
				keyAttributeValue = strings.TrimSpace(
					attribute.Val,
				)

			case strings.EqualFold(
				attribute.Key,
				"content",
			):
				contentAttributeValue = strings.TrimSpace(
					attribute.Val,
				)
			}
		}

		for _, targetValue := range targetValues {
			if strings.EqualFold(
				keyAttributeValue,
				targetValue,
			) {
				return contentAttributeValue
			}
		}
	}

	for childNode := htmlNode.FirstChild; childNode != nil; childNode = childNode.NextSibling {
		contentValue := findMetaContent(
			childNode,
			keyAttributeName,
			targetValues,
		)

		if contentValue != "" {
			return contentValue
		}
	}

	return ""
}

// resolveImageURLは相対URLを絶対URLへ変換します。
func resolveImageURL(
	pageURL *url.URL,
	imageURL string,
) (string, error) {
	parsedImageURL, parseError := url.Parse(
		strings.TrimSpace(imageURL),
	)

	if parseError != nil {
		return "", parseError
	}

	resolvedImageURL := pageURL.ResolveReference(
		parsedImageURL,
	)

	if resolvedImageURL.Scheme != "http" &&
		resolvedImageURL.Scheme != "https" {
		return "", nil
	}

	return resolvedImageURL.String(), nil
}
