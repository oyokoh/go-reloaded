package main

import "regexp"

func FixPunctuation(text string) string {

	// 1. Remove spaces BEFORE punctuation (handles groups like ... !! ?!)
	re1 := regexp.MustCompile(`\s+([.,!?:;]+)`)
	text = re1.ReplaceAllString(text, "$1")

	// 2. Ensure ONE space AFTER punctuation (except end of line)
	re2 := regexp.MustCompile(`([.,!?:;]+)([^\s.,!?:;])`)
	text = re2.ReplaceAllString(text, "$1 $2")

	// 3. Normalize multiple spaces → single space
	re3 := regexp.MustCompile(`\s+`)
	text = re3.ReplaceAllString(text, " ")

	return text
}