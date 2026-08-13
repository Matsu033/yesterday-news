package model

import "time"

// Userはusersテーブルの1ユーザーを表します。
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	RegistedTime time.Time `json:"registedTime"`
}
