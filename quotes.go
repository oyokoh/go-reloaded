package main

import "regexp"

func FixQuotes(text string) string {

	// Fix single quotes
	re1 := regexp.MustCompile(`'\s*(.*?)\s*'`)
	text = re1.ReplaceAllString(text, "'$1'")

	// Fix double quotes
	re2 := regexp.MustCompile(`"\s*(.*?)\s*"`)
	text = re2.ReplaceAllString(text, "\"$1\"")

	return text
}
