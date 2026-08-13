package service

import (
	"context"
	"errors"
	"html"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"yesterday-news/backend/model"
)

const (
	maxNewsCount     = 10
	maxSummaryLength = 140

	// タイトル同士を同じ話題と判断する基準。
	// 小さくすると異なる記事もまとまりやすくなる。
	clusterSimilarityThreshold = 0.38
)

var htmlTagPattern = regexp.MustCompile(
	`<[^>]*>`,
)

// FeedSourceは取得対象のRSSを表す。
type FeedSource struct {
	Name     string
	Category string
	URL      string
	Priority int
}

// NewsServiceはニュース取得・変換処理を担当する。
type NewsService struct {
	rssClient   *RSSClient
	ogpClient   *OGPClient
	feedSources []FeedSource
}

// NewNewsServiceはNewsServiceを作成する。
func NewNewsService(
	rssClient *RSSClient,
	feedSources []FeedSource,
) *NewsService {
	return &NewsService{
		rssClient: rssClient,
		ogpClient: NewOGPClient(
			8 * time.Second,
		),
		feedSources: feedSources,
	}
}

// fetchedItemはRSS記事と取得元情報をまとめた内部用データ。
type fetchedItem struct {
	item         RSSItem
	feedName     string
	category     string
	feedPriority int
}

// newsCandidateはクラスタリング前の記事候補。
type newsCandidate struct {
	title       string
	summary     string
	category    string
	source      string
	publishedAt time.Time
	articleURL  string
	titleGrams  map[string]struct{}

	categoryPriority int
	isTopNews        bool
}

// newsClusterは同じ出来事と判断された記事の集合。
type newsCluster struct {
	articles []newsCandidate
}

// CreateNewsListは複数RSSから前日の記事を取得し、
// 同じ出来事をまとめて重要な10件を返す。
func (s *NewsService) CreateNewsList(
	ctx context.Context,
) ([]model.News, error) {
	items, err := s.fetchAllFeeds(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().In(
		japanLocation(),
	)

	yesterdayStart, todayStart := calculateYesterdayRange(
		now,
	)

	candidates := createCandidates(
		items,
		yesterdayStart,
		todayStart,
	)

	if len(candidates) == 0 {
		return []model.News{}, nil
	}

	clusters := clusterCandidates(
		candidates,
	)

	selectedClusters := selectImportantClusters(
		clusters,
		maxNewsCount,
	)

	newsList := make(
		[]model.News,
		0,
		len(selectedClusters),
	)

	for index, cluster := range selectedClusters {
		representative := selectRepresentativeArticle(
			cluster,
		)

		sourceCount := countUniqueSources(
			cluster,
		)

		category := selectClusterCategory(
			cluster,
		)

		newsList = append(
			newsList,
			model.News{
				ID:          int64(index + 1),
				Title:       representative.title,
				Summary:     representative.summary,
				Category:    category,
				Source:      createSourceLabel(cluster),
				PublishedAt: representative.publishedAt,
				ImageURL:    "",
				ArticleURL:  representative.articleURL,
			},
		)

		log.Printf(
			"話題を選択しました: title=%s category=%s sources=%d articles=%d score=%d",
			representative.title,
			category,
			sourceCount,
			len(cluster.articles),
			calculateClusterScore(cluster),
		)
	}

	s.enrichNewsImages(
		ctx,
		newsList,
	)

	return newsList, nil
}

// enrichNewsImagesは選択済みニュースの記事ページから
// OGP画像を並行して取得します。
//
// 画像取得に失敗してもニュース一覧の作成は継続し、
// ImageURLは空文字のままにします。
func (s *NewsService) enrichNewsImages(
	ctx context.Context,
	newsList []model.News,
) {
	if s.ogpClient == nil ||
		len(newsList) == 0 {
		return
	}

	const maximumConcurrentRequests = 4

	semaphore := make(
		chan struct{},
		maximumConcurrentRequests,
	)

	var waitGroup sync.WaitGroup

	for index := range newsList {
		index := index

		if strings.TrimSpace(
			newsList[index].ArticleURL,
		) == "" {
			continue
		}

		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			select {
			case semaphore <- struct{}{}:
				defer func() {
					<-semaphore
				}()

			case <-ctx.Done():
				return
			}

			imageURL, err := s.ogpClient.FetchImageURL(
				ctx,
				newsList[index].ArticleURL,
			)

			if err != nil {
				log.Printf(
					"OGP画像の取得に失敗しました: title=%s error=%v",
					newsList[index].Title,
					err,
				)

				return
			}

			newsList[index].ImageURL = imageURL

			if imageURL == "" {
				log.Printf(
					"OGP画像が見つかりませんでした: title=%s",
					newsList[index].Title,
				)

				return
			}

			log.Printf(
				"OGP画像を取得しました: title=%s image=%s",
				newsList[index].Title,
				imageURL,
			)
		}()
	}

	waitGroup.Wait()
}

// createCandidatesはRSS記事をニュース候補へ変換する。
//
// 同じ記事が主要RSSとカテゴリRSSの両方にある場合、
// 記事自体は1件にまとめ、カテゴリ情報を統合する。
func createCandidates(
	items []fetchedItem,
	yesterdayStart time.Time,
	todayStart time.Time,
) []newsCandidate {
	candidates := make(
		[]newsCandidate,
		0,
		len(items),
	)

	candidateIndexByTitle := make(
		map[string]int,
	)

	for _, fetched := range items {
		publishedAt, ok := parsePublishedAt(
			fetched.item.PublishedAt,
		)

		if !ok {
			continue
		}

		if !isWithinRange(
			publishedAt,
			yesterdayStart,
			todayStart,
		) {
			continue
		}

		title, publisher := splitGoogleNewsTitle(
			fetched.item.Title,
		)

		title = strings.TrimSpace(
			title,
		)

		if title == "" {
			continue
		}

		normalizedTitle := normalizeTitle(
			title,
		)

		if normalizedTitle == "" {
			continue
		}

		source := strings.TrimSpace(
			publisher,
		)

		if source == "" {
			source = fetched.feedName
		}

		existingIndex, exists :=
			candidateIndexByTitle[normalizedTitle]

		if exists {
			existing := &candidates[existingIndex]

			// 主要RSSに存在したことを記録する。
			if fetched.category == "主要" {
				existing.isTopNews = true
			}

			// 主要よりも国内・スポーツなどの
			// 具体的なカテゴリーを優先する。
			if shouldReplaceCategory(
				existing.category,
				existing.categoryPriority,
				fetched.category,
				fetched.feedPriority,
			) {
				existing.category = fetched.category
				existing.categoryPriority =
					fetched.feedPriority
			}

			// より新しい公開時刻があれば更新する。
			if publishedAt.After(
				existing.publishedAt,
			) {
				existing.publishedAt = publishedAt
			}

			continue
		}

		category := fetched.category
		isTopNews := category == "主要"

		// 主要RSSだけに存在する時点では、
		// 一般カテゴリーとして保持する。
		if category == "主要" {
			category = "一般"
		}

		candidate := newsCandidate{
			title:       title,
			summary:     cleanDescription(fetched.item.Description),
			category:    category,
			source:      source,
			publishedAt: publishedAt,
			articleURL: strings.TrimSpace(
				fetched.item.Link,
			),
			titleGrams: createBigrams(
				normalizedTitle,
			),
			categoryPriority: fetched.feedPriority,
			isTopNews:        isTopNews,
		}

		candidates = append(
			candidates,
			candidate,
		)

		candidateIndexByTitle[normalizedTitle] =
			len(candidates) - 1
	}

	sort.Slice(
		candidates,
		func(i int, j int) bool {
			return candidates[i].publishedAt.After(
				candidates[j].publishedAt,
			)
		},
	)

	return candidates
}

// shouldReplaceCategoryは既存カテゴリーを変更するか判断する。
func shouldReplaceCategory(
	currentCategory string,
	currentPriority int,
	newCategory string,
	newPriority int,
) bool {
	if newCategory == "主要" {
		return false
	}

	if currentCategory == "一般" ||
		currentCategory == "主要" {
		return true
	}

	if newPriority > currentPriority {
		return true
	}

	// 優先度が同じ場合はカテゴリー順位を使い、
	// RSSの並行取得順に左右されないようにする。
	if newPriority == currentPriority {
		return categoryRank(newCategory) >
			categoryRank(currentCategory)
	}

	return false
}

// categoryRankはカテゴリー選択時の順位を返す。
func categoryRank(
	category string,
) int {
	switch category {
	case "国内":
		return 60
	case "ビジネス":
		return 50
	case "テクノロジー":
		return 40
	case "スポーツ":
		return 30
	case "エンタメ":
		return 20
	case "一般":
		return 10
	default:
		return 0
	}
}

// clusterCandidatesは似ているタイトルの記事をまとめる。
func clusterCandidates(
	candidates []newsCandidate,
) []newsCluster {
	clusters := make(
		[]newsCluster,
		0,
		len(candidates),
	)

	for _, candidate := range candidates {
		bestClusterIndex := -1
		bestSimilarity := 0.0

		for index, cluster := range clusters {
			similarity := calculateClusterSimilarity(
				candidate,
				cluster,
			)

			if similarity > bestSimilarity {
				bestSimilarity = similarity
				bestClusterIndex = index
			}
		}

		if bestClusterIndex >= 0 &&
			bestSimilarity >= clusterSimilarityThreshold {
			clusters[bestClusterIndex].articles =
				append(
					clusters[bestClusterIndex].articles,
					candidate,
				)

			continue
		}

		clusters = append(
			clusters,
			newsCluster{
				articles: []newsCandidate{
					candidate,
				},
			},
		)
	}

	return clusters
}

// calculateClusterSimilarityは候補記事とクラスタ内記事の
// 最大類似度を返す。
func calculateClusterSimilarity(
	candidate newsCandidate,
	cluster newsCluster,
) float64 {
	maxSimilarity := 0.0

	for _, article := range cluster.articles {
		similarity := jaccardSimilarity(
			candidate.titleGrams,
			article.titleGrams,
		)

		if similarity > maxSimilarity {
			maxSimilarity = similarity
		}
	}

	return maxSimilarity
}

// createBigramsは文字列を2文字単位の集合に変換する。
func createBigrams(
	value string,
) map[string]struct{} {
	runes := []rune(
		value,
	)

	grams := make(
		map[string]struct{},
	)

	if len(runes) == 0 {
		return grams
	}

	if len(runes) == 1 {
		grams[string(runes)] = struct{}{}

		return grams
	}

	for index := 0; index < len(runes)-1; index++ {
		gram := string(
			runes[index : index+2],
		)

		grams[gram] = struct{}{}
	}

	return grams
}

// jaccardSimilarityは2つの集合の類似度を計算する。
func jaccardSimilarity(
	left map[string]struct{},
	right map[string]struct{},
) float64 {
	if len(left) == 0 || len(right) == 0 {
		return 0
	}

	intersectionCount := 0

	for gram := range left {
		if _, exists := right[gram]; exists {
			intersectionCount++
		}
	}

	unionCount := len(left) +
		len(right) -
		intersectionCount

	if unionCount == 0 {
		return 0
	}

	return float64(intersectionCount) /
		float64(unionCount)
}

// selectImportantClustersは重要度順に話題を選ぶ。
func selectImportantClusters(
	clusters []newsCluster,
	limit int,
) []newsCluster {
	if len(clusters) == 0 {
		return []newsCluster{}
	}

	sort.SliceStable(
		clusters,
		func(i int, j int) bool {
			leftScore := calculateClusterScore(
				clusters[i],
			)

			rightScore := calculateClusterScore(
				clusters[j],
			)

			if leftScore == rightScore {
				leftArticle := selectRepresentativeArticle(
					clusters[i],
				)

				rightArticle := selectRepresentativeArticle(
					clusters[j],
				)

				return leftArticle.publishedAt.After(
					rightArticle.publishedAt,
				)
			}

			return leftScore > rightScore
		},
	)

	return selectWithCategoryBalance(
		clusters,
		limit,
	)
}

// calculateClusterScoreは話題の重要度を計算する。
func calculateClusterScore(
	cluster newsCluster,
) int {
	sourceCount := countUniqueSources(
		cluster,
	)

	articleCount := len(
		cluster.articles,
	)

	score := sourceCount*60 +
		articleCount*10

	if clusterAppearsInTopNews(cluster) {
		score += 120
	}

	// カテゴリーが判定できている記事を少し優先する。
	if selectClusterCategory(cluster) != "一般" {
		score += 20
	}

	return score
}

// clusterAppearsInTopNewsは主要ニュース掲載の有無を返す。
func clusterAppearsInTopNews(
	cluster newsCluster,
) bool {
	for _, article := range cluster.articles {
		if article.isTopNews {
			return true
		}
	}

	return false
}

// selectWithCategoryBalanceはカテゴリーの偏りを抑えて選ぶ。
func selectWithCategoryBalance(
	clusters []newsCluster,
	limit int,
) []newsCluster {
	if len(clusters) <= limit {
		return clusters
	}

	selected := make(
		[]newsCluster,
		0,
		limit,
	)

	selectedIndexes := make(
		map[int]struct{},
	)

	categoryCounts := make(
		map[string]int,
	)

	const initialCategoryLimit = 2

	// 最初は各カテゴリー最大2件まで選択する。
	for index, cluster := range clusters {
		if len(selected) >= limit {
			break
		}

		category := selectClusterCategory(
			cluster,
		)

		if categoryCounts[category] >=
			initialCategoryLimit {
			continue
		}

		selected = append(
			selected,
			cluster,
		)

		selectedIndexes[index] = struct{}{}
		categoryCounts[category]++
	}

	// 10件に満たない場合は重要度順に補う。
	for index, cluster := range clusters {
		if len(selected) >= limit {
			break
		}

		if _, exists := selectedIndexes[index]; exists {
			continue
		}

		selected = append(
			selected,
			cluster,
		)
	}

	return selected
}

// selectClusterCategoryは話題全体のカテゴリーを決める。
func selectClusterCategory(
	cluster newsCluster,
) string {
	categoryCounts := make(
		map[string]int,
	)

	for _, article := range cluster.articles {
		category := article.category

		if category == "" ||
			category == "主要" {
			category = "一般"
		}

		categoryCounts[category]++
	}

	bestCategory := "一般"
	bestCount := 0
	bestRank := categoryRank(
		bestCategory,
	)

	for category, count := range categoryCounts {
		rank := categoryRank(
			category,
		)

		if count > bestCount ||
			(count == bestCount && rank > bestRank) {
			bestCategory = category
			bestCount = count
			bestRank = rank
		}
	}

	return bestCategory
}

// selectRepresentativeArticleは画面に表示する代表記事を選ぶ。
func selectRepresentativeArticle(
	cluster newsCluster,
) newsCandidate {
	representative := cluster.articles[0]

	for _, article := range cluster.articles[1:] {
		currentScore := calculateRepresentativeScore(
			representative,
		)

		newScore := calculateRepresentativeScore(
			article,
		)

		if newScore > currentScore {
			representative = article
			continue
		}

		if newScore == currentScore &&
			article.publishedAt.After(
				representative.publishedAt,
			) {
			representative = article
		}
	}

	return representative
}

// calculateRepresentativeScoreは代表記事としての優先度を返す。
func calculateRepresentativeScore(
	article newsCandidate,
) int {
	score := 0

	if article.category != "一般" {
		score += 20
	}

	if article.summary != "" &&
		article.summary !=
			"記事の詳細はリンク先で確認できます。" {
		score += 10
	}

	if article.articleURL != "" {
		score += 5
	}

	return score
}

// countUniqueSourcesは異なる媒体数を返す。
func countUniqueSources(
	cluster newsCluster,
) int {
	sources := make(
		map[string]struct{},
	)

	for _, article := range cluster.articles {
		source := strings.TrimSpace(
			article.source,
		)

		if source == "" {
			continue
		}

		sources[source] = struct{}{}
	}

	return len(sources)
}

// createSourceLabelは画面用の情報源表示を作る。
func createSourceLabel(
	cluster newsCluster,
) string {
	representative := selectRepresentativeArticle(
		cluster,
	)

	sourceCount := countUniqueSources(
		cluster,
	)

	if sourceCount <= 1 {
		return representative.source
	}

	return representative.source +
		" ほか" +
		strconv.Itoa(sourceCount-1) +
		"媒体"
}

// fetchAllFeedsはすべてのRSSを並行して取得する。
func (s *NewsService) fetchAllFeeds(
	ctx context.Context,
) ([]fetchedItem, error) {
	var (
		wg           sync.WaitGroup
		mu           sync.Mutex
		allItems     []fetchedItem
		successCount int
	)

	for _, feedSource := range s.feedSources {
		feedSource := feedSource

		wg.Add(1)

		go func() {
			defer wg.Done()

			items, err := s.rssClient.Fetch(
				ctx,
				feedSource.URL,
			)

			if err != nil {
				log.Printf(
					"RSS取得に失敗しました: source=%s error=%v",
					feedSource.Name,
					err,
				)

				return
			}

			convertedItems := make(
				[]fetchedItem,
				0,
				len(items),
			)

			for _, item := range items {
				convertedItems = append(
					convertedItems,
					fetchedItem{
						item:         item,
						feedName:     feedSource.Name,
						category:     feedSource.Category,
						feedPriority: feedSource.Priority,
					},
				)
			}

			mu.Lock()

			allItems = append(
				allItems,
				convertedItems...,
			)

			successCount++

			mu.Unlock()
		}()
	}

	wg.Wait()

	if successCount == 0 {
		return nil, errors.New(
			"すべてのRSS取得に失敗しました",
		)
	}

	return allItems, nil
}

// splitGoogleNewsTitleは記事タイトルと媒体名を分割する。
//
// 例:
// 「ニュースタイトル - NHK」
// title: 「ニュースタイトル」
// source: 「NHK」
func splitGoogleNewsTitle(
	value string,
) (
	string,
	string,
) {
	value = strings.TrimSpace(
		value,
	)

	separatorIndex := strings.LastIndex(
		value,
		" - ",
	)

	if separatorIndex == -1 {
		return value, ""
	}

	title := strings.TrimSpace(
		value[:separatorIndex],
	)

	source := strings.TrimSpace(
		value[separatorIndex+3:],
	)

	return title, source
}

// normalizeTitleは類似度計算用にタイトルを正規化する。
func normalizeTitle(
	title string,
) string {
	title = strings.ToLower(
		title,
	)

	var builder strings.Builder

	for _, character := range title {
		if unicode.IsSpace(character) {
			continue
		}

		if unicode.IsPunct(character) ||
			unicode.IsSymbol(character) {
			continue
		}

		builder.WriteRune(
			character,
		)
	}

	return builder.String()
}

// calculateYesterdayRangeは日本時間での前日範囲を返す。
func calculateYesterdayRange(
	now time.Time,
) (
	time.Time,
	time.Time,
) {
	location := japanLocation()

	now = now.In(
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

	return yesterdayStart, todayStart
}

// isWithinRangeは時刻がstart以上end未満か判定する。
func isWithinRange(
	publishedAt time.Time,
	start time.Time,
	end time.Time,
) bool {
	publishedAt = publishedAt.In(
		japanLocation(),
	)

	return !publishedAt.Before(start) &&
		publishedAt.Before(end)
}

// cleanDescriptionはRSS概要からHTMLタグを取り除く。
func cleanDescription(
	description string,
) string {
	description = html.UnescapeString(
		description,
	)

	description = htmlTagPattern.ReplaceAllString(
		description,
		"",
	)

	description = strings.Join(
		strings.Fields(description),
		" ",
	)

	if description == "" {
		return "記事の詳細はリンク先で確認できます。"
	}

	runes := []rune(
		description,
	)

	if len(runes) > maxSummaryLength {
		return string(
			runes[:maxSummaryLength],
		) + "..."
	}

	return description
}

// parsePublishedAtはRSSの日付をtime.Timeへ変換する。
func parsePublishedAt(
	value string,
) (
	time.Time,
	bool,
) {
	value = strings.TrimSpace(
		value,
	)

	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC3339,
		time.RFC3339Nano,
		time.RFC822Z,
		time.RFC822,
		"Mon, 2 Jan 2006 15:04:05 MST",
		"2006-01-02T15:04:05Z07:00",
	}

	for _, format := range formats {
		parsedTime, err := time.Parse(
			format,
			value,
		)

		if err == nil {
			return parsedTime.In(
				japanLocation(),
			), true
		}
	}

	return time.Time{}, false
}

// japanLocationは日本時間を返す。
func japanLocation() *time.Location {
	location, err := time.LoadLocation(
		"Asia/Tokyo",
	)

	if err != nil {
		return time.FixedZone(
			"JST",
			9*60*60,
		)
	}

	return location
}
