package service

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ValidateMorseFormat(input string) (bool, error) {
	// 1. Guard clause: check if the input string is empty
	if len(input) == 0 {
		return false, fmt.Errorf("input cannot be empty")
	}

	// 2. Iterate through each character in the input string
	for _, char := range input {
		// 3. Simple and fast check: only '.', '-', ' ' are allowed
		if char != '.' && char != '-' && char != ' ' {
			return false, fmt.Errorf("invalid character found: %c", char)
		}
	}

	// If the loop completes without errors, the string is valid
	return true, nil
}

func buildReverseMorseMap() map[string]rune {
	reverse := make(map[string]rune, len(morse.DefaultMorse))
	for char, code := range morse.DefaultMorse {
		reverse[code] = char
	}
	return reverse
}

func ConvertMorseToText(morseCode string) (string, error) {
	normalized := strings.TrimSpace(morseCode)
	if len(normalized) == 0 {
		return "", fmt.Errorf("input cannot be empty")
	}

	isValid, err := ValidateMorseFormat(morseCode)
	if !isValid {
		return "", err
	}

	reverseMorse := buildReverseMorseMap()
	var result strings.Builder

	words := strings.Split(normalized, "   ")
	for wi, word := range words {
		letters := strings.Fields(word)
		if len(letters) == 0 {
			continue
		}

		for _, letterCode := range letters {
			letter, ok := reverseMorse[letterCode]
			if !ok {
				return "", fmt.Errorf("invalid Morse code: %s", letterCode)
			}
			result.WriteRune(letter)
		}

		if wi < len(words)-1 {
			result.WriteRune(' ')
		}
	}

	return result.String(), nil
}

func ConvertTextToMorse(text string) (string, error) {
	var (
		result string
	)
	// Check if the input string is empty
	if len(text) == 0 {
		return "", fmt.Errorf("input cannot be empty")
	}
	normalizedText := strings.Join(strings.Fields(text), " ") // Normalize spaces in the input text
	for _, char := range normalizedText {
		if char == ' ' { // Handle spaces between words in text
			result += "   "
			continue
		}
		char = unicode.ToUpper(char)
		morseCode, ok := morse.DefaultMorse[char] // Convert text to Morse code using the morse package
		if !ok {
			return "", fmt.Errorf("invalid character: %c", char)
		}
		result += morseCode + " "
	}
	return strings.TrimSpace(result), nil
}

func Conversation(input string) (string, error) {
	isMorse, err := ValidateMorseFormat(input)
	if err != nil {
		return "", err
	}
	if isMorse {
		return ConvertMorseToText(input)
	}
	return ConvertTextToMorse(input)
}
