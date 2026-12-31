package main

import (
	"bufio"
	"cmp"
	"compress/gzip"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	high = iota
	medium
	low
)

//go:embed page.html
var pageHTML string

var (
	page = template.Must(template.New("").Parse(pageHTML))

	stamp    = regexp.MustCompile(`^[^[]*?\d\d:\d\d:\d\d`)
	process  = regexp.MustCompile(`dnsmasq\[\d+\]`)
	query    = regexp.MustCompile(`query\[\S+\] (\S+) from (\S+)`)
	answer   = regexp.MustCompile(`(reply|cached)(?:-stale)? (\S+) is (\S+)`)
	lease    = regexp.MustCompile(`DHCPACK\(\S+\) (\S+) \S+ (\S+)`)
	noVowels = regexp.MustCompile(`(?i)[bcdfghjklmnpqrstvwxz\d]{6}`)
	longPart = regexp.MustCompile(`[^.]{40}`)
	homeName = regexp.MustCompile(`^[^.]+$|\.(lan|local|home|internal|invalid|arpa)$`)
	twoPart  = regexp.MustCompile(`(?i)\.(ac|co|com|edu|gob|gov|mil|ne|net|or|org)\.[a-z]{2}$`)
)

func logsIn(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		return []string{path}, nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var logs []string
	written := map[string]time.Time{}
	for _, e := range entries {
		name := filepath.Join(path, e.Name())
		info, err := os.Stat(name)
		if err != nil {
			return nil, err
		}

		if info.Mode().IsRegular() {
			logs = append(logs, name)
			written[name] = info.ModTime()
		}
	}

	slices.SortStableFunc(logs, func(a, b string) int { return written[a].Compare(written[b]) })

	return logs, nil
}

func domainOf(name string) string {
	labels := strings.Split(name, ".")
	keep := 2 // example.com
	if twoPart.MatchString(name) {
		keep = 3 // example.co.uk
	}

	return strings.Join(labels[max(0, len(labels)-keep):], ".")
}

func looksRandom(name string) bool {
	label, _, _ := strings.Cut(domainOf(name), ".")
	if strings.HasPrefix(label, "xn--") || homeName.MatchString(name) {
		return false
	}

	return len(label) >= 10 && noVowels.MatchString(label)
}

func find(logs []string) (found []*weird, lookups int, err error) {
	askedBy := map[string]string{}
	names := map[string][]string{}
	aliases := map[string]bool{}
	chains := map[string]*chain{}
	seen := map[[3]string]*weird{}
	sent := map[[3]string]bool{}

	var fileSaved time.Time

	add := func(level int, line, name, domain, why, text string) {
		key := [3]string{askedBy[name], domain, why}
		when := stamp.FindString(line)
		if seen[key] == nil {
			seen[key] = &weird{
				Level:     level,
				Device:    askedBy[name],
				Domain:    domain,
				Why:       why,
				First:     when,
				Example:   name,
				firstDate: dateOf(when, fileSaved),
			}
			found = append(found, seen[key])
		}

		if one := [3]string{askedBy[name], domain, text}; text != "" && !sent[one] {
			sent[one] = true
			seen[key].Texts = append(seen[key].Texts, text)
		}

		seen[key].Last = when
		seen[key].Count++
	}

	for _, log := range logs {
		f, err := os.Open(log)
		if err != nil {
			return nil, 0, err
		}

		info, err := f.Stat()
		if err != nil {
			return nil, 0, err
		}

		fileSaved = info.ModTime()
		var text io.Reader = f
		if strings.HasSuffix(log, ".gz") {
			text, err = gzip.NewReader(f)
			if err != nil {
				return nil, 0, fmt.Errorf("%s: %w", log, err)
			}
		}

		lines := bufio.NewScanner(text)
		for lines.Scan() {
			id := process.FindString(lines.Text())
			if chains[id] == nil {
				chains[id] = &chain{}
			}

			c := chains[id]
			if m := query.FindStringSubmatch(lines.Text()); m != nil {
				lookups++
				askedBy[m[1]] = m[2]
				c.answered, c.aliasFrom = "", ""
				if text := hiddenText(m[1]); text != "" {
					add(high, lines.Text(), m[1], domainOf(m[1]), "text hidden in names", text)
				} else if longPart.MatchString(m[1]) && !homeName.MatchString(m[1]) && !aliases[m[1]] {
					add(low, lines.Text(), m[1], domainOf(m[1]), "long names", "")
				}

				if looksRandom(m[1]) {
					_, ending, _ := strings.Cut(domainOf(m[1]), ".")
					add(medium, lines.Text(), m[1], "*."+ending, "random-looking names", "")
				}
			} else if m := answer.FindStringSubmatch(lines.Text()); m != nil {
				source, name, value := m[1], m[2], m[3]
				if name != c.answered && source != c.aliasFrom {
					c.asked = name
				}

				if name != c.asked {
					aliases[name] = true
				}

				c.answered, c.aliasFrom = name, ""
				if value == "<CNAME>" {
					c.aliasFrom = source
				}

				ip, err := netip.ParseAddr(value)
				if err == nil && ip.IsPrivate() && !homeName.MatchString(c.asked) {
					add(high, lines.Text(), c.asked, domainOf(c.asked), "leads into the network, to "+value, "")
				}
			} else if m := lease.FindStringSubmatch(lines.Text()); m != nil && !slices.Contains(names[m[1]], m[2]) {
				names[m[1]] = append(names[m[1]], m[2])
			}
		}

		f.Close()
		if err := lines.Err(); err != nil {
			return nil, 0, fmt.Errorf("%s: %w", log, err)
		}
	}

	for _, w := range found {
		w.Names = strings.Join(names[w.Device], ", ")
		w.Texts, w.More = firstTexts(w.Texts)
	}

	slices.SortStableFunc(found, func(a, b *weird) int {
		return cmp.Or(a.Level-b.Level, a.firstDate.Compare(b.firstDate))
	})

	return found, lookups, nil
}

func main() {
	if len(os.Args) != 2 {
		fail("usage: slaw <log or folder> > report.html")
	}

	logs, err := logsIn(os.Args[1])
	if err != nil {
		fail(err)
	}

	found, lookups, err := find(logs)
	if err != nil {
		fail(err)
	}

	if lookups == 0 {
		fail("no lookups found in " + os.Args[1])
	}

	rows := map[int]int{}
	for _, w := range found {
		rows[w.Level]++
	}

	err = page.Execute(os.Stdout, map[string]any{
		"Found":   found,
		"High":    rows[high],
		"Medium":  rows[medium],
		"Low":     rows[low],
		"Lookups": lookups,
	})
	if err != nil {
		fail(err)
	}
}

func fail(why any) {
	fmt.Fprintln(os.Stderr, why)
	os.Exit(1)
}
