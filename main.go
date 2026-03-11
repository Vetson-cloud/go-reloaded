package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <input.txt> <output.txt>")
		return
	}

	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Printf("❌ Error reading file: %v\n", err)
		return
	}

	// Step 1: Handle (hex), (bin), and Casing commands
	words := strings.Fields(string(content))
	processedWords := handleCommands(words)
	text := strings.Join(processedWords, " ")

	// Step 2: Handle Punctuation, Quotes, and Grammar
	finalResult := handleFormatting(text)

	os.WriteFile(os.Args[2], []byte(finalResult), 0644)
	
	fmt.Println("===============================================")
	fmt.Println("       GO-RELOADED: PROCESS COMPLETE          ")
	fmt.Println("===============================================")
	fmt.Printf(" 📂 Input: %s | 💾 Output: %s\n", os.Args[1], os.Args[2])
	fmt.Println("===============================================")
}

func handleCommands(words []string) []string {
	for i := 0; i < len(words); i++ {
		cleanCmd := strings.ToLower(strings.Trim(words[i], "(),"))
		switch cleanCmd {
		case "hex", "bin":
			base := 16
			if cleanCmd == "bin" { base = 2 }
			if i > 0 {
				val, err := strconv.ParseInt(words[i-1], base, 64)
				if err == nil {
					words[i-1] = strconv.FormatInt(val, 10)
					words = append(words[:i], words[i+1:]...)
					i--
				}
			}
		case "up", "low", "cap":
			count, toRemove := 1, 1
			if strings.Contains(words[i], ",") && i+1 < len(words) {
				if n, err := strconv.Atoi(strings.Trim(words[i+1], "()")); err == nil {
					count, toRemove = n, 2
				}
			}
			for j := 1; j <= count && (i-j) >= 0; j++ {
				idx := i - j
				if cleanCmd == "up" { words[idx] = strings.ToUpper(words[idx])
				} else if cleanCmd == "low" { words[idx] = strings.ToLower(words[idx])
				} else if cleanCmd == "cap" {
					runes := []rune(strings.ToLower(words[idx]))
					if len(runes) > 0 { words[idx] = strings.ToUpper(string(runes[0])) + string(runes[1:]) }
				}
			}
			words = append(words[:i], words[i+toRemove:]...)
			i--
		}
	}
	return words
}

func handleFormatting(text string) string {
	// 1. Punctuation Magnet: Snap marks to the left
	text = regexp.MustCompile(`\s+([.,!?:;]+)`).ReplaceAllString(text, "$1")
	// 2. Punctuation Spacing: Ensure one space after
	text = regexp.MustCompile(`([.,!?:;]+)([^.,!?:;\s])`).ReplaceAllString(text, "$1 $2")
	
	// 3. Apostrophe/Quote Hugger: Fixes ' word ' into 'word'
	text = regexp.MustCompile(`'\s+([^']+?)\s+'`).ReplaceAllString(text, "'$1'")
	text = regexp.MustCompile(`"\s+([^"]+?)\s+"`).ReplaceAllString(text, "\"$1\"")

	// 4. Grammar A/An
	words := strings.Fields(text)
	for i := 0; i < len(words)-1; i++ {
		curr := strings.ToLower(words[i])
		if curr == "a" || curr == "an" {
			next := strings.TrimLeft(strings.ToLower(words[i+1]), "'\"")
			if len(next) > 0 {
				vowels := "aeiouh"
				if strings.Contains(vowels, string(next[0])) {
					if words[i] == "a" { words[i] = "an" } else if words[i] == "A" { words[i] = "An" }
				} else {
					if words[i] == "an" { words[i] = "a" } else if words[i] == "An" { words[i] = "A" }
				}
			}
		}
	}
	
	res := strings.Join(words, " ")
	if len(res) > 0 { res = strings.ToUpper(string(res[0])) + res[1:] }
	return res
}