package utils

import "regexp"

func Sanitize(input string) string {
	sanitizeRule := `[^a-zA-Zа-яА-ЯёЁ0-9\s., !?-]`
	re := regexp.MustCompile(sanitizeRule)
	return re.ReplaceAllString(input, "")
}
