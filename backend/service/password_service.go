package service

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const passwordHashCost = 12

// HashPasswordは、入力されたパスワードをbcryptでハッシュ化する。
func HashPassword(plainPassword string) (string, error) {
	hashedPasswordBytes, err := bcrypt.GenerateFromPassword(
		[]byte(plainPassword),
		passwordHashCost,
	)
	if err != nil {
		return "", fmt.Errorf(
			"パスワードのハッシュ化に失敗しました: %w",
			err,
		)
	}

	hashedPassword := string(hashedPasswordBytes)

	return hashedPassword, nil
}

// IsPasswordCorrectは、入力されたパスワードと保存済みのハッシュを比較する。
func IsPasswordCorrect(
	plainPassword string,
	savedPasswordHash string,
) bool {
	err := bcrypt.CompareHashAndPassword(
		[]byte(savedPasswordHash),
		[]byte(plainPassword),
	)

	return err == nil
}
