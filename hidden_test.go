package main

import "testing"

func TestHiddenText(t *testing.T) {
	for name, want := range map[string]string{
		"757365723d616e6e61.drop.example":                        "user=anna",
		"757365723D616E6E61.drop.example":                        "user=anna",
		"ovzwk4r5mfxg4yi.drop.example":                           "user=anna",
		"07.757365723d616e6e61.u.drop.example.co.uk":             "user=anna",
		"757365723d616e6e6120.66696c653d6b657973.drop.example":   "user=anna file=keys",
		"757365723d616e6e61206.6696c653d6b657973.7.drop.example": "user=anna file=keys",
		"7468657265206973.drop.example":                          "there is",

		"757365723d61.6e6e61.device.example":                  "",
		"616e6e61.drop.example":                               "",
		"9f3c1ab87e02d45566c9e8a1b07f3d2c.device.example":     "",
		"4e1b7f2c-9a3d-4c55-8e21-7d0f6b9a2c13.device.example": "",
		"5757434229656164.device.example":                     "",
		"staticcontentdelivery.shop.example":                  "",
		"connectivitycheck.gstatic.com":                       "",
		"www.example.com":                                     "",
	} {
		if got := hiddenText(name); got != want {
			t.Errorf("%s: found %q, want %q", name, got, want)
		}
	}
}
