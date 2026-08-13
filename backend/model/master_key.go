package model

import "time"

// MasterKeyは外部サービスのAPIキーなどを管理する情報です。
type MasterKey struct {
	ID        int64     `json:"id"`
	KeyName   string    `json:"key_name"`
	KeyValue  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
