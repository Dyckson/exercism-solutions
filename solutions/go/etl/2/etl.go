package etl

import (
	"strings"
	)

func Transform(in map[int][]string) map[string]int {
	out := make(map[string]int)
	for score, words := range in {
		for _, word := range words {
			out[strings.ToLower(word)] = score
		}
	}
	return out
}
