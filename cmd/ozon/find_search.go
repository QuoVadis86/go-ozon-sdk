package main

import (
	"sort"
	"strings"
)

func rankMethods(methods []methodInfo, query string, limit int) []methodInfo {
	type ranked struct {
		info  methodInfo
		score int
	}
	var matches []ranked
	for _, method := range methods {
		if score := methodSearchScore(query, method); score > 0 {
			matches = append(matches, ranked{method, score})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		left, right := matches[i].info, matches[j].info
		if len(left.Method) != len(right.Method) {
			return len(left.Method) < len(right.Method)
		}
		return left.Service+"."+left.Method < right.Service+"."+right.Method
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	result := make([]methodInfo, len(matches))
	for i, match := range matches {
		result[i] = match.info
	}
	return result
}

// methodSearchScore matches every supplied API keyword against bundled method
// names, paths, and descriptions. The caller decides which keywords to use.
func methodSearchScore(query string, info methodInfo) int {
	method := strings.ToLower(info.Method)
	service := strings.ToLower(info.Service)
	normalized := strings.ToLower(strings.TrimSpace(query))
	if normalized == method || normalized == service+"."+method {
		return 100
	}
	path := strings.ToLower(operationFor(info.Service, info.Method).Path)
	description := strings.ToLower(firstSummary(info.Description))
	score := 0
	for _, word := range strings.Fields(strings.ToLower(query)) {
		word = strings.Trim(word, ",.;:/")
		if word == "" {
			continue
		}
		variants := []string{word}
		if strings.HasSuffix(word, "s") && len(word) > 4 {
			variants = append(variants, strings.TrimSuffix(word, "s"))
		}
		matched := 0
		for _, term := range variants {
			switch {
			case strings.Contains(method, term):
				matched = 12
			case strings.Contains(path, term):
				if matched < 8 {
					matched = 8
				}
			case service == term:
				if matched < 4 {
					matched = 4
				}
			case strings.Contains(description, term):
				if matched < 2 {
					matched = 2
				}
			}
		}
		if matched == 0 {
			return 0
		}
		score += matched
	}
	if score == 0 {
		return 0
	}
	if !strings.Contains(normalized, "update") && !strings.Contains(normalized, "import") && !strings.Contains(normalized, "create") && !strings.Contains(normalized, "delete") {
		if strings.HasPrefix(method, "get") || strings.HasSuffix(method, "list") || strings.Contains(method, "listv") {
			score += 2
		}
	}
	if info.Deprecated {
		score -= 8
	}
	if score < 1 {
		return 1
	}
	return score
}
