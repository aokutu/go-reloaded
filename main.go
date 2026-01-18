package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <inputfile> <resultsfile>")
		os.Exit(1)
	}

	sampleFile := os.Args[1]
	resultsFile := os.Args[2]

	content, err := os.ReadFile(sampleFile)
	if err != nil {
		fmt.Println("SAMPLE FILE MISSING")
		os.Exit(1)
	}

	// 1️⃣ Trim and split into words
	text := trimEnds(string(content))
	words := slicing(text)

    words = mergeCommands(words)

	// 2️⃣ Merge punctuation and single quotes
	words = mergePunctuations(words)
	words = mergeSingleQuotes(words)

	// 3️⃣ Fix indefinite articles ("a" -> "an")
	words = fixIndefiniteArticle(words)

	// 4️⃣ Convert hex and binary numbers
	words = enforceHex(words)
	words = enforceBin(words)

	// 5️⃣ Apply commands like (up), (low), (cap)
	modifiers := findModifierIndex(words)
	words = enforceCommands(words, modifiers)

	// 6️⃣ Join words and write to results file
	output := strings.Join(words, " ")

	 output = fixPunctuationSpacing(output)
	if err := os.WriteFile(resultsFile, []byte(output), 0644); err != nil {
		fmt.Println("Error writing results.txt:", err)
		os.Exit(1)
	}

	fmt.Println("Processing complete. Output written to", resultsFile)
}

// ----------------- Utility Functions -----------------

func trimEnds(s string) string {
	return strings.TrimSpace(s)
}

func slicing(s string) []string {
	return strings.Fields(s)
}

// Merge commands that got split because of spaces, e.g., "(cap, 6)" -> one word
func mergeCommands(words []string) []string {
	var result []string
	i := 0
	for i < len(words) {
		w := words[i]
		if strings.HasPrefix(w, "(") && !strings.HasSuffix(w, ")") {
			// command is split across multiple words
			j := i + 1
			for j < len(words) && !strings.HasSuffix(words[j], ")") {
				j++
			}
			if j < len(words) {
				// merge w...words[j]
				merged := strings.Join(words[i:j+1], " ")
				result = append(result, merged)
				i = j + 1
				continue
			}
		}
		result = append(result, w)
		i++
	}
	return result
}



func mergePunctuations(words []string) []string {
	isPunct := func(token string) bool {
		for _, r := range token {
			if r != '.' && r != ',' && r != '?' && r != '!' {
				return false
			}
		}
		return true
	}

	var result []string
	var buffer string

	for _, w := range words {
		if isPunct(w) {
			buffer += w
		} else {
			if buffer != "" && len(result) > 0 {
				result[len(result)-1] += buffer
				buffer = ""
			}
			result = append(result, w)
		}
	}

	if buffer != "" && len(result) > 0 {
		result[len(result)-1] += buffer
	}

	return result
}



func mergeSingleQuotes(words []string) []string {
	var result []string
	inQuotes := false
	var buffer []string

	for _, w := range words {
		trimmed := strings.TrimSpace(w)
	    
		if trimmed == "'" {
			if !inQuotes {
				inQuotes = true
				buffer = []string{}
			} else {
				// Process buffer inside quotes
				quotedText := strings.Join(buffer, " ")
				quotedWords := slicing(quotedText)           // split into words
				quotedWords = fixIndefiniteArticle(quotedWords) // fix "a" -> "an"
				quotedText = strings.Join(quotedWords, " ")
				quotedText = fixPunctuationSpacing(quotedText)  // fix punctuation

				quoted := "'" + quotedText + "'"
				result = append(result, quoted)
				inQuotes = false
				buffer = nil
			}
			continue
		}

		if inQuotes {
			if trimmed != "" {
				buffer = append(buffer, trimmed)
			}
		} else {
			result = append(result, w)
		}
	}

	if inQuotes && len(buffer) > 0 {
		// handle unclosed quotes (optional)
		quoted := "'" + strings.Join(buffer, " ")
		result = append(result, quoted)
	}

	return result
}





func fixIndefiniteArticle(words []string) []string {
	isVowelOrH := func(r rune) bool {
		switch r {
		case 'a', 'e', 'i', 'o', 'u', 'h':
			return true
		}
		return false
	}

	for i := 0; i < len(words)-1; i++ {
		word := words[i]
		next := strings.ToLower(strings.TrimLeft(words[i+1], ".,!?;:'\""))
		if (word == "a" || word == "A") && len(next) > 0 {
			firstRune := []rune(next)[0]
			if isVowelOrH(firstRune) {
				if word == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}
	return words
}

// ----------------- Hex and Bin -----------------

func enforceHex(words []string) []string {
	for i := 1; i < len(words); i++ {
		if strings.ToLower(words[i]) == "(hex)" {
			if n, err := strconv.ParseInt(words[i-1], 16, 64); err == nil {
				words[i-1] = strconv.FormatInt(n, 10)
				words[i] = ""
			}
		}
	}
	return cleanSlice(words)
}

func enforceBin(words []string) []string {
	for i := 1; i < len(words); i++ {
		if strings.ToLower(words[i]) == "(bin)" {
			if n, err := strconv.ParseInt(words[i-1], 2, 64); err == nil {
				words[i-1] = strconv.FormatInt(n, 10)
				words[i] = ""
			}
		}
	}
	return cleanSlice(words)
}

func cleanSlice(words []string) []string {
	var cleaned []string
	for _, w := range words {
		if w != "" {
			cleaned = append(cleaned, w)
		}
	}
	return cleaned
}

// ----------------- Commands -----------------

func findModifierIndex(words []string) map[int]string {
    result := make(map[int]string)
    for i, w := range words {
        // remove trailing punctuation like ,.!? after the command
        trimmed := strings.TrimRight(w, ",.!?")
        if strings.HasPrefix(trimmed, "(") && strings.HasSuffix(trimmed, ")") {
            result[i] = trimmed
        }
    }
    return result
}



func enforceCommands(words []string, cmds map[int]string) []string {
	for idx, cmd := range cmds {
		action, count := parseCommand(cmd)
		for i := idx - 1; i >= 0 && count > 0; i-- {
			if words[i] == "" {
				continue
			}

			// Apply command ignoring punctuation attached to the word
			baseWord := strings.TrimRight(words[i], ".,!?")
			switch action {
			case "up":
				words[i] = strings.Replace(words[i], baseWord, strings.ToUpper(baseWord), 1)
			case "low":
				words[i] = strings.Replace(words[i], baseWord, strings.ToLower(baseWord), 1)
			case "cap":
				words[i] = strings.Replace(words[i], baseWord, capitalize(baseWord), 1)
			}
			count--
		}
	}

	// remove command tokens after applying
	return cleanCommands(words)
}


/*
func cleanCommands(words []string) []string {
	var cleaned []string
	for _, w := range words {
		// check if it's a command with optional punctuation
		trimmed := strings.TrimSpace(w)
		if strings.HasPrefix(trimmed, "(") && strings.Contains(trimmed, ")") {
			// extract any punctuation after the closing parenthesis
			punct := ""
			if idx := strings.Index(trimmed, ")"); idx != -1 && idx+1 < len(trimmed) {
				punct = trimmed[idx+1:]
			}
			// skip the command but keep punctuation attached to previous word
			if len(cleaned) > 0 && punct != "" {
				cleaned[len(cleaned)-1] += punct
			}
			continue // skip adding command itself
		}
		cleaned = append(cleaned, w)
	}
	return cleaned
} */

func cleanCommands(words []string) []string {
	var cleaned []string
	for _, w := range words {
		trimmed := strings.TrimSpace(w)
		if strings.HasPrefix(trimmed, "(") && strings.Contains(trimmed, ")") {
			// skip command entirely
			continue
		}
		cleaned = append(cleaned, w)
	}
	return cleaned
}



func parseCommand(s string) (string, int) {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "()")            // remove surrounding parentheses
	parts := strings.Split(s, ",")       // split at comma
	action := strings.ToLower(strings.TrimSpace(parts[0])) // remove spaces
	count := 1                            // default

	if len(parts) == 2 {
		// remove any spaces before/after the number
		if n, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
			count = n
		}
	}

	return action, count
}


func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}


// ----------------- Utility Functions -----------------

func fixPunctuationSpacing(s string) string {
	punct := []string{":", ",", ".", "!", "?"}
	for _, p := range punct {
		// Remove space before punctuation
		s = strings.ReplaceAll(s, " "+p, p)
		// Ensure a space **after comma, colon, etc.**, if not already
		if p == "," || p == ":" {
			s = strings.ReplaceAll(s, string(p), string(p)+" ")
		}
	}
	// Remove extra spaces (in case double spaces appear)
	s = strings.Join(strings.Fields(s), " ")
	return s
}


