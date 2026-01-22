package collector

import (
	"strconv"
	"strings"
)

// ParseRangeList parses range list strings like "0-3,8-11" or "0,1,2,3"
// Returns a slice of integers representing all values in the range list
func ParseRangeList(rangeList string) ([]int, error) {
	var values []int
	parts := strings.Split(rangeList, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.Contains(part, "-") {
			// Range format: "0-3"
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				continue
			}
			start, err1 := strconv.Atoi(strings.TrimSpace(rangeParts[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(rangeParts[1]))
			if err1 != nil || err2 != nil {
				continue
			}
			for i := start; i <= end; i++ {
				values = append(values, i)
			}
		} else {
			// Single value: "0"
			value, err := strconv.Atoi(part)
			if err != nil {
				continue
			}
			values = append(values, value)
		}
	}

	return values, nil
}
