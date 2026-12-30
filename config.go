package main

// weird is one row of the report: a device, a domain and what is odd about it.
type weird struct {
	Level   int
	Device  string
	Names   string // what the device calls itself
	Domain  string
	Why     string
	Count   int
	First   string
	Last    string
	Example string // one full name that was looked up
	Text    string // what is hidden in that name
}
