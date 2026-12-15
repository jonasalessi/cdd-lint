package prompt

import (
	"strconv"
	"strings"
)

// limitText is the limit input pre-filled from limit; 0, the default of
// the project type, leaves it empty.
func limitText(limit int) string {
	if limit == 0 {
		return ""
	}
	return strconv.Itoa(limit)
}

// parsedLimit reads the limit input back; an empty input keeps the default
// of the project type, 0.
func parsedLimit(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	return limit, nil
}

// parseCSV splits a comma-separated input, trimming entries and dropping
// empty ones.
func parseCSV(raw string) []string {
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
