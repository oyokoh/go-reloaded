package main

import "strings"

func FixArticles(text string) string {

	words := strings.Fields(text)

	for i := 0; i < len(words)-1; i++ {

		if strings.ToLower(words[i]) == "a" {

			first := strings.ToLower(string(words[i+1][0]))

			if strings.ContainsAny(first, "aeiouh") {
				words[i] = "an"
			}
		}
	}

	return strings.Join(words, " ")
}
