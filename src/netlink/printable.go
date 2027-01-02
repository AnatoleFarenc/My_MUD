package netlink

import (
	"strings"
	"unicode"
)

const maxShown = 200

func printable(line string) string {
	clean := strings.Map(func(c rune) rune {
		if unicode.IsControl(c) {
			return -1
		}
		return c
	}, line)
	clean = strings.TrimSpace(clean)
	if r := []rune(clean); len(r) > maxShown {
		return string(r[:maxShown]) + "..."
	}
	return clean
}
