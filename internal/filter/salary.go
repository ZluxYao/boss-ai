package filter

import (
	"regexp"
	"strconv"
	"strings"
)

var salaryPattern = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*-\s*(\d+(?:\.\d+)?)\s*K(?:\s*[·xX*]\s*(\d+)\s*薪)?`)
var dailySalaryPattern = regexp.MustCompile(`(\d+)\s*-\s*(\d+)\s*元\s*/\s*天`)

type SalaryRange struct {
	MinK   *int
	MaxK   *int
	Months *int
}

type Compensation struct {
	Min  *int
	Max  *int
	Unit string
}

func ParseSalary(text string) SalaryRange {
	text = NormalizeBossDigits(text)
	match := salaryPattern.FindStringSubmatch(strings.TrimSpace(text))
	if len(match) == 0 {
		return SalaryRange{}
	}

	minK := roundedNumber(match[1])
	maxK := roundedNumber(match[2])
	result := SalaryRange{MinK: &minK, MaxK: &maxK}
	if match[3] != "" {
		months, _ := strconv.Atoi(match[3])
		result.Months = &months
	}
	return result
}

func ParseCompensation(text string) Compensation {
	normalized := NormalizeBossDigits(text)
	if daily := dailySalaryPattern.FindStringSubmatch(normalized); len(daily) > 0 {
		minValue, _ := strconv.Atoi(daily[1])
		maxValue, _ := strconv.Atoi(daily[2])
		return Compensation{Min: &minValue, Max: &maxValue, Unit: "day_cny"}
	}
	monthly := ParseSalary(normalized)
	if monthly.MinK != nil {
		return Compensation{Min: monthly.MinK, Max: monthly.MaxK, Unit: "month_k"}
	}
	return Compensation{}
}

// MatchesCompensation 区分“最低档达标”和“最高档达标”。
// 例如 180-280 元/天，在 upper_bound=250 时通过，在 lower_bound=250 时不通过。
func MatchesCompensation(value Compensation, unit string, minimum int, strategy string, includeUnknown bool) bool {
	if value.Min == nil || value.Max == nil || value.Unit == "" {
		return includeUnknown
	}
	if unit != "" && value.Unit != unit {
		return false
	}
	if minimum <= 0 {
		return true
	}
	if strategy == "lower_bound" {
		return *value.Min >= minimum
	}
	return *value.Max >= minimum
}

// BOSS 的部分薪资数字由私有字体区字符承载，文本采集后需要还原为普通数字。
func NormalizeBossDigits(text string) string {
	return strings.Map(func(value rune) rune {
		if value >= '\uE030' && value <= '\uE039' {
			return '0' + (value - '\uE030')
		}
		return value
	}, text)
}

// ContainsPrivateDigits 判断文本是否含 BOSS 私有字体字符。字体映射会动态变化，
// 列表阶段不能把字符码直接当作真实数字，只能等待详情页再次确认。
func ContainsPrivateDigits(text string) bool {
	return strings.ContainsFunc(text, func(value rune) bool {
		return value >= '\uE030' && value <= '\uE039'
	})
}

func roundedNumber(raw string) int {
	value, _ := strconv.ParseFloat(raw, 64)
	return int(value + 0.5)
}

func MatchesMinimum(salary SalaryRange, expectedMin int, strategy string, includeUnknown bool) bool {
	if salary.MinK == nil || salary.MaxK == nil {
		return includeUnknown
	}
	if strategy == "lower_bound" {
		return *salary.MinK >= expectedMin
	}
	return *salary.MaxK >= expectedMin
}
