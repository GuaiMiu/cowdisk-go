package password

import (
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

// Hash 统一使用 bcrypt 保存口令哈希，避免明文或弱摘要落库。
func Hash(raw string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(strings.TrimSpace(raw)), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// Verify 校验明文口令与数据库哈希是否匹配。
func Verify(hashed string, raw string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(strings.TrimSpace(raw)))
}
