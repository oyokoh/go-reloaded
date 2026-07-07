package main

import (
	"strconv"
	"strings"
)

func HandleConversions(text string) string {

	words := strings.Fields(text)
	var result []string

	for i := 0; i < len(words); i++ {

		w := words[i]

		// ===== HEX (handles 1E(hex)years) =====
		if strings.Contains(w, "(hex)") {

			parts := strings.Split(w, "(hex)")
			numStr := parts[0]
			rest := ""
			if len(parts) > 1 {
				rest = parts[1]
			}

			n, err := strconv.ParseInt(numStr, 16, 64)
			if err == nil {
				newWord := strconv.Itoa(int(n)) + rest
				result = append(result, newWord)
				continue
			}
		}

		// ===== BIN (handles 1010(bin)years) =====
		if strings.Contains(w, "(bin)") {

			parts := strings.Split(w, "(bin)")
			numStr := parts[0]
			rest := ""
			if len(parts) > 1 {
				rest = parts[1]
			}

			n, err := strconv.ParseInt(numStr, 2, 64)
			if err == nil {
				newWord := strconv.Itoa(int(n)) + rest
				result = append(result, newWord)
				continue
			}
		}

		// ===== NORMAL (hex) =====
		if w == "(hex)" && len(result) > 0 {
			n, err := strconv.ParseInt(result[len(result)-1], 16, 64)
			if err == nil {
				result[len(result)-1] = strconv.Itoa(int(n))
			}
			continue
		}

		// ===== NORMAL (bin) =====
		if w == "(bin)" && len(result) > 0 {
			n, err := strconv.ParseInt(result[len(result)-1], 2, 64)
			if err == nil {
				result[len(result)-1] = strconv.Itoa(int(n))
			}
			continue
		}

		// ===== MODIFIERS =====
		if strings.HasPrefix(w, "(up") ||
			strings.HasPrefix(w, "(low") ||
			strings.HasPrefix(w, "(cap") {

			n := 1

			if strings.HasSuffix(w, ",") && i+1 < len(words) {
				num := strings.Trim(words[i+1], ")")
				val, err := strconv.Atoi(num)
				if err == nil {
					n = val
					i++
				}
			}

			for j := 0; j < n && len(result)-1-j >= 0; j++ {

				idx := len(result) - 1 - j

				if strings.HasPrefix(w, "(up") {
					result[idx] = strings.ToUpper(result[idx])
				}

				if strings.HasPrefix(w, "(low") {
					result[idx] = strings.ToLower(result[idx])
				}

				if strings.HasPrefix(w, "(cap") {
					word := result[idx]
					if len(word) > 0 {
						result[idx] = strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
					}
				}
			}

			continue
		}

		// ===== NORMAL WORD =====
		result = append(result, w)
	}

	return strings.Join(result, " ")
}