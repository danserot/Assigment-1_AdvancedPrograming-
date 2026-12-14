package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

func Tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func BuildIndex(titles map[int]string) map[string][]int {
	index := make(map[string][]int)

	for id, title := range titles {
		seen := make(map[string]bool)
		for _, word := range Tokenize(title) {
			if !seen[word] {
				index[word] = append(index[word], id)
				seen[word] = true
			}
		}
	}

	for _, ids := range index {
		sort.Ints(ids)
	}
	return index
}

func Search(index map[string][]int, query string) []int {
	words := Tokenize(query)
	result := []int{}
	if len(words) == 0 {
		return result
	}
	result = append(result, index[words[0]]...)

	for _, word := range words[1:] {
		ids := index[word]
		common := []int{}
		i, j := 0, 0

		for i < len(result) && j < len(ids) {
			switch {
			case result[i] < ids[j]:
				i++
			case result[i] > ids[j]:
				j++
			default:
				common = append(common, result[i])
				i++
				j++
			}
		}

		result = common
		if len(result) == 0 {
			break
		}
	}
	return result
}

func TopWords(index map[string][]int, n int) []string {
	if n <= 0 {
		return []string{}
	}

	words := make([]string, 0, len(index))
	for word := range index {
		words = append(words, word)
	}

	sort.Slice(words, func(i, j int) bool {
		a, b := words[i], words[j]
		if len(index[a]) != len(index[b]) {
			return len(index[a]) > len(index[b])
		}
		return a < b
	})

	if n > len(words) {
		n = len(words)
	}
	top := make([]string, 0, n)
	for _, word := range words[:n] {
		top = append(top, fmt.Sprintf("%s(%d)", word, len(index[word])))
	}
	return top
}

func main() {
	titles := map[int]string{
		1: "Learning Go: Basics and Beyond",
		2: "Concurrency in Go",
		3: "Web Development with Go and Gin",
		4: "Databases for Go Developers",
		5: "Testing Web Applications",
		6: "Go Concurrency Patterns",
	}

	index := BuildIndex(titles)
	fmt.Printf("distinct words: %d\n", len(index))
	fmt.Printf("index[%q]: %v\n", "go", index["go"])

	for _, query := range []string{"go concurrency", "WEB", "gin, go!", "rust", "  "} {
		fmt.Printf("search %q: %v\n", query, Search(index, query))
	}
	fmt.Printf("top 4: %v\n", TopWords(index, 4))
}