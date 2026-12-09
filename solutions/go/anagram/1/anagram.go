package anagram

import (
	"slices"
	"strings"
)

func Detect(subject string, candidates []string) []string {
	var result []string
	lowerSubject := strings.ToLower(subject)
	sortedSubject := sortString(lowerSubject)

	for _, candidate := range candidates {
		lowerCandidate := strings.ToLower(candidate)

		if lowerSubject == lowerCandidate || len(lowerSubject) != len(lowerCandidate) {
			continue
		}

		if sortString(lowerCandidate) == sortedSubject {
			result = append(result, candidate)
		}
	}

	return result
}

func sortString(s string) string {
	runes := []rune(s)
	slices.Sort(runes)
	return string(runes)
}
