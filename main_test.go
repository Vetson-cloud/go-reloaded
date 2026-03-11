package main

import (
	"strings"
	"testing"
)

func TestFullLogic(t *testing.T) {
	// 1. Test Multiple Words (up, 2)
	words1 := []string{"this", "is", "exciting", "(up,", "2)"}
	res1 := handleCommands(words1)
	if strings.Join(res1, " ") != "this IS EXCITING" {
		t.Errorf("Group UP failed. Got: %s", strings.Join(res1, " "))
	}

	// 2. Test Capitalize (cap)
	words2 := []string{"welcome", "to", "the", "bridge", "(cap)"}
	res2 := handleCommands(words2)
	if res2[3] != "Bridge" {
		t.Errorf("Capitalize failed. Expected Bridge, Got: %s", res2[3])
	}

	// 3. Test Punctuation and Groups
	input3 := "I was thinking ... You were right"
	res3 := handleFormatting(input3)
	expected3 := "I was thinking... You were right"
	if res3 != expected3 {
		t.Errorf("Punctuation group failed. Got: %s", res3)
	}

	// 4. Test Single Quotes
	input4 := "I am ' awesome '"
	res4 := handleFormatting(input4)
	if res4 != "I am 'awesome'" {
		t.Errorf("Quotes failed. Got: %s", res4)
	}

	// 5. Test A vs An (Vowels)
	input5 := "There it was. A amazing rock!"
	res5 := handleFormatting(input5)
	if !strings.Contains(res5, "An amazing") {
		t.Errorf("A/An vowel failed. Got: %s", res5)
	}

	// 6. Test A vs An (Silent H)
	input6 := "it was a hour ago"
	res6 := handleFormatting(input6)
	if !strings.Contains(res6, "an hour") {
		t.Errorf("A/An 'h' failed. Got: %s", res6)
	}
}