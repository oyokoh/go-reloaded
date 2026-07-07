package main

import (
	"strconv"
	"strings"
)

func remove(slice []string, i int) []string {
	return append(slice[:i], slice[i+1:]...)
}

func Capitalize(word string) string {

	if len(word) == 0 {
		return word
	}

	return strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
}

func extractNumber(token string) int {

	token = strings.Trim(token, "()")
	parts := strings.Split(token, ",")

	if len(parts) != 2 {
		return 1
	}

	n, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 1
	}

	return n
}
