package uid

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// NewSortableID 生成带时间前缀的 ID，保证大致按创建时间排序。
func NewSortableID(now time.Time) string {
	random := make([]byte, 5)
	if _, err := rand.Read(random); err != nil {
		// 随机源异常时退化为时间戳字符串，至少保证 ID 仍可生成。
		return fmt.Sprintf("%013d%013d", now.UTC().UnixMilli(), now.UnixNano())
	}
	return fmt.Sprintf("%013d%s", now.UTC().UnixMilli(), hex.EncodeToString(random))
}
