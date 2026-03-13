package parser

import (
	"fmt"
	"strings"
	"time"
)

func ParseUTCTimestamp(value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, fmt.Errorf("must be RFC3339 UTC")
	}
	if !strings.HasSuffix(value, "Z") {
		return time.Time{}, fmt.Errorf("must be RFC3339 UTC")
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("must be RFC3339 UTC")
	}
	if parsed.Location() != time.UTC {
		return time.Time{}, fmt.Errorf("must be RFC3339 UTC")
	}
	return parsed, nil
}
