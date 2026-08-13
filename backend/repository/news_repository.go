package repository

import (
	"context"
	"database/sql"
	"fmt"

	"yesterday-news/backend/model"
)

// NewsRepositoryはnewsテーブルへのアクセスを担当します。
type NewsRepository struct {
	databaseConnection *sql.DB
}

// NewNewsRepositoryはNewsRepositoryを生成します。
func NewNewsRepository(
	databaseConnection *sql.DB,
) *NewsRepository {
	return &NewsRepository{
		databaseConnection: databaseConnection,
	}
}

// FindAllはニュースを公開日時の新しい順で取得します。
func (newsRepository *NewsRepository) FindAll(
	ctx context.Context,
	limit int,
) ([]model.News, error) {
	if limit <= 0 {
		return []model.News{}, nil
	}

	const selectNewsQuery = `
		SELECT
			id,
			title,
			summary,
			category,
			source,
			published_at,
			image_url,
			article_url
		FROM news
		ORDER BY published_at DESC, id DESC
		LIMIT $1
	`

	newsRows, queryError :=
		newsRepository.databaseConnection.QueryContext(
			ctx,
			selectNewsQuery,
			limit,
		)

	if queryError != nil {
		return nil, fmt.Errorf(
			"ニュース一覧の取得に失敗しました: %w",
			queryError,
		)
	}
	defer newsRows.Close()

	newsList := make(
		[]model.News,
		0,
		limit,
	)

	for newsRows.Next() {
		var newsItem model.News

		scanError := newsRows.Scan(
			&newsItem.ID,
			&newsItem.Title,
			&newsItem.Summary,
			&newsItem.Category,
			&newsItem.Source,
			&newsItem.PublishedAt,
			&newsItem.ImageURL,
			&newsItem.ArticleURL,
		)

		if scanError != nil {
			return nil, fmt.Errorf(
				"ニュース情報の読み取りに失敗しました: %w",
				scanError,
			)
		}

		newsList = append(
			newsList,
			newsItem,
		)
	}

	if rowsError := newsRows.Err(); rowsError != nil {
		return nil, fmt.Errorf(
			"ニュース一覧の読み取り中にエラーが発生しました: %w",
			rowsError,
		)
	}

	return newsList, nil
}

// ReplaceAllはnewsテーブルの内容を新しいニュース一覧で置き換えます。
func (newsRepository *NewsRepository) ReplaceAll(
	ctx context.Context,
	newsList []model.News,
) error {
	databaseTransaction, transactionError :=
		newsRepository.databaseConnection.BeginTx(
			ctx,
			nil,
		)

	if transactionError != nil {
		return fmt.Errorf(
			"ニュース更新用トランザクションの開始に失敗しました: %w",
			transactionError,
		)
	}

	transactionCompleted := false

	defer func() {
		if !transactionCompleted {
			_ = databaseTransaction.Rollback()
		}
	}()

	_, deleteError := databaseTransaction.ExecContext(
		ctx,
		`DELETE FROM news`,
	)

	if deleteError != nil {
		return fmt.Errorf(
			"既存ニュースの削除に失敗しました: %w",
			deleteError,
		)
	}

	const insertNewsQuery = `
		INSERT INTO news (
			title,
			summary,
			category,
			source,
			published_at,
			image_url,
			article_url
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7
		)
	`

	insertNewsStatement, prepareError :=
		databaseTransaction.PrepareContext(
			ctx,
			insertNewsQuery,
		)

	if prepareError != nil {
		return fmt.Errorf(
			"ニュース保存用SQLの準備に失敗しました: %w",
			prepareError,
		)
	}
	defer insertNewsStatement.Close()

	for _, newsItem := range newsList {
		_, insertError := insertNewsStatement.ExecContext(
			ctx,
			newsItem.Title,
			newsItem.Summary,
			newsItem.Category,
			newsItem.Source,
			newsItem.PublishedAt,
			newsItem.ImageURL,
			newsItem.ArticleURL,
		)

		if insertError != nil {
			return fmt.Errorf(
				"ニュースの保存に失敗しました: title=%q: %w",
				newsItem.Title,
				insertError,
			)
		}
	}

	if commitError := databaseTransaction.Commit(); commitError != nil {
		return fmt.Errorf(
			"ニュース更新の確定に失敗しました: %w",
			commitError,
		)
	}

	transactionCompleted = true

	return nil
}
