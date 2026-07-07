package main

func ProcessText(text string) string {

	text = HandleConversions(text)
	text = FixPunctuation(text)
	text = FixQuotes(text)
	text = FixArticles(text)

	return text
}
