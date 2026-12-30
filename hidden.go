package main

import (
	"encoding/base32"
	"encoding/hex"
	"regexp"
	"strings"
)

const shortestText = 8

var (
	number   = regexp.MustCompile(`^\d+$`)
	readable = regexp.MustCompile(`^[ -~\s]*([a-z]{4}|[A-Z]{4})[ -~\s]*$`)
	noPad    = base32.StdEncoding.WithPadding(base32.NoPadding)
)

func decode(encoded string) string {
	text, err := hex.DecodeString(encoded)
	if err != nil {
		text, err = noPad.DecodeString(strings.ToUpper(encoded))
	}

	if err != nil || len(text) < shortestText || number.MatchString(encoded) || !readable.Match(text) {
		return ""
	}

	return string(text)
}

func hiddenText(name string) string {
	var longest string
	labels := strings.Split(name, ".")
	for i := range labels {
		var joined string
		for _, label := range labels[i:] {
			joined += label
			if text := decode(joined); len(text) > len(longest) {
				longest = text
			}

			if len(label) < noPad.EncodedLen(shortestText) {
				break
			}
		}
	}

	return longest
}
