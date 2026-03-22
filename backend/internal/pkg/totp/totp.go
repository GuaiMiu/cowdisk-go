package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	secretBytes   = 20
	timeStep      = 30
	allowedDrift  = 1
	codeDigits    = 6
)

var base32Encoder = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateSecret 生成兼容 Google Authenticator 的 base32 密钥。
func GenerateSecret() (string, error) {
	buf := make([]byte, secretBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base32Encoder.EncodeToString(buf), nil
}

// BuildOTPAuthURL 组装 otpauth URL，前端可直接转二维码。
func BuildOTPAuthURL(issuer string, accountName string, secret string) string {
	issuer = strings.TrimSpace(issuer)
	accountName = strings.TrimSpace(accountName)
	label := url.PathEscape(issuer + ":" + accountName)
	values := url.Values{}
	values.Set("secret", strings.TrimSpace(secret))
	values.Set("issuer", issuer)
	values.Set("algorithm", "SHA1")
	values.Set("digits", strconv.Itoa(codeDigits))
	values.Set("period", strconv.Itoa(timeStep))
	return "otpauth://totp/" + label + "?" + values.Encode()
}

// ValidateCode 校验当前时间窗口附近的 TOTP，容忍轻微客户端时钟漂移。
func ValidateCode(secret string, code string, now time.Time) bool {
	normalizedCode := strings.TrimSpace(code)
	if len(normalizedCode) != codeDigits {
		return false
	}
	for offset := -allowedDrift; offset <= allowedDrift; offset++ {
		if generateCode(secret, now.Add(time.Duration(offset*timeStep)*time.Second)) == normalizedCode {
			return true
		}
	}
	return false
}

func generateCode(secret string, now time.Time) string {
	key, err := base32Encoder.DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		return ""
	}
	counter := uint64(now.UTC().Unix() / timeStep)
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)

	mac := hmac.New(sha1.New, key)
	_, _ = mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	binaryCode := (int(sum[offset])&0x7f)<<24 |
		(int(sum[offset+1])&0xff)<<16 |
		(int(sum[offset+2])&0xff)<<8 |
		(int(sum[offset+3]) & 0xff)
	return fmt.Sprintf("%06d", binaryCode%1000000)
}
