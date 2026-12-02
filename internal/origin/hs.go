package origin

import (
	"fmt"
	"strings"
	"unicode"
)

// NormalizeHS 去掉税则号中的点、空格等分隔符并统一大写。
// 例如 "6109.10" -> "610910"。
func NormalizeHS(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) || unicode.IsLetter(r) {
			b.WriteRune(unicode.ToUpper(r))
		}
	}
	return b.String()
}

// Heading 返回品目号（HS 前 4 位），税则号不足 4 位时返回错误。
func Heading(hs string) (string, error) {
	if len(hs) < 4 {
		return "", fmt.Errorf("税则号 %q 不足 4 位，无法确定品目", hs)
	}
	return hs[:4], nil
}

// Chapter 返回章号（HS 前 2 位），税则号不足 2 位时返回错误。
func Chapter(hs string) (string, error) {
	if len(hs) < 2 {
		return "", fmt.Errorf("税则号 %q 不足 2 位，无法确定章号", hs)
	}
	return hs[:2], nil
}
