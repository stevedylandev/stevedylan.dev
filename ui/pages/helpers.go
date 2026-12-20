package pages

import (
	"strconv"
	"strings"
)

// itemOpacity computes the CV timeline fade:
// --item-opacity: i === 0 ? 1 : 1 - (i / (n-1)) * 0.6
func itemOpacity(i, n int) string {
	if i == 0 {
		return "1"
	}
	s := strconv.FormatFloat(1-(float64(i)/float64(n-1))*0.6, 'f', -1, 64)
	return strings.TrimRight(strings.TrimRight(s, "0"), ".")
}

func fmtInt(n int) string { return strconv.Itoa(n) }
