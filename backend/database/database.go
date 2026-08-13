package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Openは環境変数DATABASE_URLを使ってPostgreSQLへ接続します。
func Open() (*sql.DB, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, errors.New(
			"環境変数DATABASE_URLが設定されていません",
		)
	}

	databaseConnection, err := sql.Open(
		"pgx",
		databaseURL,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"データベース接続の作成に失敗しました: %w",
			err,
		)
	}

	databaseConnection.SetMaxOpenConns(10)
	databaseConnection.SetMaxIdleConns(5)
	databaseConnection.SetConnMaxLifetime(
		30 * time.Minute,
	)

	databaseContext, cancelDatabaseConnection :=
		context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
	defer cancelDatabaseConnection()

	err = databaseConnection.PingContext(
		databaseContext,
	)
	if err != nil {
		databaseConnection.Close()

		return nil, fmt.Errorf(
			"データベースへの接続確認に失敗しました: %w",
			err,
		)
	}

	return databaseConnection, nil
}

// InitSchemaはアプリで使用するテーブルを作成します。
func InitSchema(
	databaseConnection *sql.DB,
) error {
	const createUsersTableSQL = `
		CREATE TABLE IF NOT EXISTS users (
			id BIGSERIAL PRIMARY KEY,
			email VARCHAR(255) NOT NULL UNIQUE,
			password_hash VARCHAR(255) NOT NULL,
			register_time TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`

	const createMasterKeysTableSQL = `
		CREATE TABLE IF NOT EXISTS master_keys (
			id BIGSERIAL PRIMARY KEY,
			master_key_hash VARCHAR(255) NOT NULL,
			register_time TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`

	databaseContext, cancelTableCreation :=
		context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
	defer cancelTableCreation()

	_, err := databaseConnection.ExecContext(
		databaseContext,
		createUsersTableSQL,
	)
	if err != nil {
		return fmt.Errorf(
			"usersテーブルの作成に失敗しました: %w",
			err,
		)
	}

	_, err = databaseConnection.ExecContext(
		databaseContext,
		createMasterKeysTableSQL,
	)
	if err != nil {
		return fmt.Errorf(
			"master_keysテーブルの作成に失敗しました: %w",
			err,
		)
	}

	return nil
}
