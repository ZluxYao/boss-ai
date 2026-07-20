package filter

import "strings"

// NormalizeEducation 将 BOSS 的同义学历文案统一成客户端使用的值。
func NormalizeEducation(value string) string {
	value = strings.TrimSpace(value)
	switch value {
	case "初中":
		return "初中及以下"
	case "中专", "中技", "中专/中技":
		return "中专/中技"
	default:
		return value
	}
}

func MatchesEducation(actual, expected string) bool {
	expected = NormalizeEducation(expected)
	return expected == "" || NormalizeEducation(actual) == expected
}
