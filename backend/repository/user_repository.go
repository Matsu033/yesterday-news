package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"yesterday-news/backend/model"
)

// UserRepositoryはusersテーブルへのアクセスを担当します。
type UserRepository struct {
	databaseConnection *sql.DB
}

// NewUserRepositoryはUserRepositoryを作成します。
func NewUserRepository(
	databaseConnection *sql.DB,
) *UserRepository {
	return &UserRepository{
		databaseConnection: databaseConnection,
	}
}

// Createは新しいユーザーを登録します。
func (userRepository *UserRepository) Create(
	ctx context.Context,
	username string,
	passwordHash string,
) (*model.User, error) {
	const query = `
		INSERT INTO users (
			username,
			password_hash
		)
		VALUES (
			$1,
			$2
		)
		RETURNING
			id,
			username,
			password_hash,
			registed_time
	`

	var user model.User

	err := userRepository.databaseConnection.QueryRowContext(
		ctx,
		query,
		username,
		passwordHash,
	).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.RegistedTime,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"ユーザーの登録に失敗しました: %w",
			err,
		)
	}

	return &user, nil
}

// FindByUsernameはユーザー名からユーザーを取得します。
func (userRepository *UserRepository) FindByUsername(
	ctx context.Context,
	username string,
) (*model.User, error) {
	const query = `
		SELECT
			id,
			username,
			password_hash,
			registed_time
		FROM users
		WHERE username = $1
	`

	var user model.User

	err := userRepository.databaseConnection.QueryRowContext(
		ctx,
		query,
		username,
	).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.RegistedTime,
	)

	if errors.Is(
		err,
		sql.ErrNoRows,
	) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf(
			"ユーザーの取得に失敗しました: %w",
			err,
		)
	}

	return &user, nil
}

// FindByIDはユーザーIDからユーザーを取得します。
func (userRepository *UserRepository) FindByID(
	ctx context.Context,
	userID int64,
) (*model.User, error) {
	const query = `
		SELECT
			id,
			username,
			password_hash,
			registed_time
		FROM users
		WHERE id = $1
	`

	var user model.User

	err := userRepository.databaseConnection.QueryRowContext(
		ctx,
		query,
		userID,
	).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.RegistedTime,
	)

	if errors.Is(
		err,
		sql.ErrNoRows,
	) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf(
			"ユーザーの取得に失敗しました: %w",
			err,
		)
	}

	return &user, nil
}

// ExistsByUsernameは同じユーザー名が既に存在するか確認します。
func (userRepository *UserRepository) ExistsByUsername(
	ctx context.Context,
	username string,
) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM users
			WHERE username = $1
		)
	`

	var exists bool

	err := userRepository.databaseConnection.QueryRowContext(
		ctx,
		query,
		username,
	).Scan(
		&exists,
	)

	if err != nil {
		return false, fmt.Errorf(
			"ユーザー名の重複確認に失敗しました: %w",
			err,
		)
	}

	return exists, nil
}

// DeleteByIDは指定されたIDのユーザーを削除します。
func (userRepository *UserRepository) DeleteByID(
	ctx context.Context,
	userID int64,
) error {
	const query = `
		DELETE FROM users
		WHERE id = $1
	`

	result, err := userRepository.databaseConnection.ExecContext(
		ctx,
		query,
		userID,
	)

	if err != nil {
		return fmt.Errorf(
			"ユーザーの削除に失敗しました: %w",
			err,
		)
	}

	affectedRows, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf(
			"削除件数の取得に失敗しました: %w",
			err,
		)
	}

	if affectedRows == 0 {
		return fmt.Errorf(
			"削除対象のユーザーが存在しません",
		)
	}

	return nil
}
