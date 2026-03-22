package dbname

import "strings"

var tablePrefix string

// SetPrefix 设置全局表名前缀，便于不同环境复用同一套模型定义。
func SetPrefix(prefix string) {
	tablePrefix = strings.TrimSpace(prefix)
}

// Table 按当前前缀拼接实际表名，避免在模型里重复处理前缀逻辑。
func Table(name string) string {
	name = strings.TrimSpace(name)
	if tablePrefix == "" || name == "" {
		return name
	}
	return tablePrefix + name
}
