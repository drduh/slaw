package main

import (
	"encoding/base32"
	"encoding/hex"
	"regexp"
	"strings"
)

const (
	shortestText  = 8
	shortestLabel = 13 // 8 characters in base32
	shownTexts    = 5
	shownLength   = 60
)

var (
	base32NoPadding = base32.StdEncoding.WithPadding(base32.NoPadding)

	onlyDigits = regexp.MustCompile(`^\d+$`)
	onlyWords  = regexp.MustCompile(`^[a-z ]+$`)
	readable   = regexp.MustCompile(`^[ -~\s]*([a-z]{4}|[A-Z]{4})[ -~\s]*$`)
)

func decode(encoded string) string {
	text, err := hex.DecodeString(encoded)
	if err != nil {
		text, err = base32NoPadding.DecodeString(strings.ToUpper(encoded))
	}

	if err != nil {
		return ""
	}

	return string(text)
}

func isText(encoded, decoded string) bool {
	if onlyDigits.MatchString(encoded) && !onlyWords.MatchString(decoded) {
		return false
	}

	return len(decoded) >= shortestText && readable.MatchString(decoded)
}

func hiddenText(name string) string {
	var longest string
	labels := strings.Split(name, ".")
	for i := range labels {
		var encoded string
		for _, label := range labels[i:] {
			encoded += label
			if text := decode(encoded); isText(encoded, text) && len(text) > len(longest) {
				longest = text
			}

			if len(label) < shortestLabel {
				break
			}
		}
	}

	return longest
}

func firstTexts(texts []string) (first []string, more int) {
	for _, text := range texts[:min(len(texts), shownTexts)] {
		if len(text) > shownLength {
			text = text[:shownLength-1] + "…"
		}

		first = append(first, text)
	}

	return first, len(texts) - len(first)
}
