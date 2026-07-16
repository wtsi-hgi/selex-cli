package utils

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func SortFields(input []string, fieldNum int) {
	sort.SliceStable(input, func(i, j int) bool {
		fi := strings.Fields(input[i])
		fj := strings.Fields(input[j])

		getField := func(f []string) float64 {
			if len(f) < fieldNum {
				return 0
			}
			v, err := strconv.ParseFloat(f[10], 64)
			if err != nil {
				return 0
			}
			return v
		}

		return getField(fi) < getField(fj)
	})
}

func GrepContents(input, pattern string) []string {
	re, _ := regexp.Compile(pattern)

	var output []string
	for _, line := range strings.Split(input, "\n") {
		if re.MatchString(line) {
			output = append(output, line)
		}
	}

	return output
}
