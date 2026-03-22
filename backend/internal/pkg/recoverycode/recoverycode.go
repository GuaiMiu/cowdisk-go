package recoverycode

import (
	"crypto/rand"
	"fmt"
	"strings"
)

const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// GenerateBatch 批量生成格式稳定的恢复码，便于用户抄录和人工输入。
func GenerateBatch(count int) ([]string, error) {
	if count <= 0 {
		return []string{}, nil
	}
	result := make([]string, 0, count)
	for i := 0; i < count; i++ {
		code, err := generateOne()
		if err != nil {
			return nil, err
		}
		result = append(result, code)
	}
	return result, nil
}

// Normalize 统一恢复码格式，避免横杠和空格影响校验结果。
func Normalize(raw string) string {
	replacer := strings.NewReplacer("-", "", " ", "")
	return strings.ToUpper(strings.TrimSpace(replacer.Replace(raw)))
}

func generateOne() (string, error) {
	left, err := randomGroup(4)
	if err != nil {
		return "", err
	}
	right, err := randomGroup(4)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%s", left, right), nil
}

func randomGroup(length int) (string, error) {
	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	result := make([]byte, length)
	for i, item := range buf {
		result[i] = alphabet[int(item)%len(alphabet)]
	}
	return string(result), nil
}
