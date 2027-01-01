package main

import "time"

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
	Texts   []string // what is hidden in the names
	More    int
	Example string // one full name that was looked up

	firstDate time.Time
}

// chain is the answer a dnsmasq process is writing, which may go through aliases.
type chain struct {
	asked     string
	answered  string
	aliasFrom string
}
