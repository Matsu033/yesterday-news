package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// MasterKeyRepositoryはmaster_keysテーブルへのアクセスを担当します。
type MasterKeyRepository struct {
	databaseConnection *sql.DB
}

// NewMasterKeyRepositoryはMasterKeyRepositoryを作成します。
func NewMasterKeyRepository(
	databaseConnection *sql.DB,
) *MasterKeyRepository {
	return &MasterKeyRepository{
		databaseConnection: databaseConnection,
	}
}

// FindLatestHashは最新のMaster Keyハッシュを取得します。
func (masterKeyRepository *MasterKeyRepository) FindLatestHash(
	ctx context.Context,
) (string, error) {
	const query = `
		SELECT master_key_hash
		FROM master_keys
		ORDER BY id DESC
		LIMIT 1
	`

	var masterKeyHash string

	err := masterKeyRepository.databaseConnection.QueryRowContext(
		ctx,
		query,
	).Scan(
		&masterKeyHash,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf(
			"Master Keyが登録されていません",
		)
	}

	if err != nil {
		return "", fmt.Errorf(
			"Master Keyの取得に失敗しました: %w",
			err,
		)
	}

	return masterKeyHash, nil
}

// InsertHashはMaster Keyのハッシュを保存します。
func (masterKeyRepository *MasterKeyRepository) InsertHash(
	ctx context.Context,
	masterKeyHash string,
) error {
	const query = `
		INSERT INTO master_keys (
			master_key_hash,
			register_time
		)
		VALUES (
			$1,
			$2
		)
	`

	_, err := masterKeyRepository.databaseConnection.ExecContext(
		ctx,
		query,
		masterKeyHash,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf(
			"Master Keyの保存に失敗しました: %w",
			err,
		)
	}

	return nil
}
