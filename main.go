package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"net/netip"
	"os"
	"regexp"
	"strings"
)

//go:embed page.html
var pageHTML string

var (
	page = template.Must(template.New("").Parse(pageHTML))

	query     = regexp.MustCompile(`query\[\w+\] (\S+) from (\S+)`)
	reply     = regexp.MustCompile(`reply (\S+) is (\S+)`)
	longLabel = regexp.MustCompile(`[^.]{40}`)
	homeName  = regexp.MustCompile(`^[^.]+$|\.(lan|local|home|internal|arpa)$`)
)

func find(log io.Reader) (found []*weird, lookups int, err error) {
	askedBy := map[string]string{}
	seen := map[[3]string]*weird{}
	add := func(name, why string) {
		labels := strings.Split(name, ".")
		domain := strings.Join(labels[max(0, len(labels)-2):], ".")
		key := [3]string{askedBy[name], domain, why}
		if seen[key] == nil {
			seen[key] = &weird{Device: askedBy[name], Domain: domain, Why: why, Example: name}
			found = append(found, seen[key])
		}

		seen[key].Count++
	}

	lines := bufio.NewScanner(log)
	for lines.Scan() {
		if m := query.FindStringSubmatch(lines.Text()); m != nil {
			lookups++
			askedBy[m[1]] = m[2]
			if longLabel.MatchString(m[1]) {
				add(m[1], "may hide data in names")
			}
		} else if m := reply.FindStringSubmatch(lines.Text()); m != nil {
			ip, err := netip.ParseAddr(m[2])
			if err == nil && ip.IsPrivate() && !homeName.MatchString(m[1]) {
				add(m[1], "leads into your network, to "+m[2])
			}
		}
	}

	return found, lookups, lines.Err()
}

func main() {
	if len(os.Args) != 2 {
		fail("usage: slaw dnsmasq.log > report.html")
	}

	f, err := os.Open(os.Args[1])
	if err != nil {
		fail(err)
	}

	found, lookups, err := find(f)
	if err != nil {
		fail(err)
	}

	if lookups == 0 {
		fail("no lookups found in " + os.Args[1])
	}

	if err := page.Execute(os.Stdout, map[string]any{"Found": found, "Lookups": lookups}); err != nil {
		fail(err)
	}
}

func fail(why any) {
	fmt.Fprintln(os.Stderr, why)
	os.Exit(1)
}
