package main

import (
	"bufio"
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

//go:embed page.html
var pageHTML string

var (
	page = template.Must(template.New("").Parse(pageHTML))

	stamp     = regexp.MustCompile(`^[^[]*?\d\d:\d\d:\d\d`)
	query     = regexp.MustCompile(`query\[\w+\] (\S+) from (\S+)`)
	reply     = regexp.MustCompile(`reply (\S+) is (\S+)`)
	longLabel = regexp.MustCompile(`[^.]{40}`)
	homeName  = regexp.MustCompile(`^[^.]+$|\.(lan|local|home|internal|arpa)$`)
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

func find(logs []string) (found []*weird, lookups int, err error) {
	askedBy := map[string]string{}
	seen := map[[3]string]*weird{}
	add := func(line, name, why string) {
		labels := strings.Split(name, ".")
		domain := strings.Join(labels[max(0, len(labels)-2):], ".")
		key := [3]string{askedBy[name], domain, why}
		when := stamp.FindString(line)
		if seen[key] == nil {
			seen[key] = &weird{Device: askedBy[name], Domain: domain, Why: why, First: when, Example: name}
			found = append(found, seen[key])
		}

		seen[key].Last = when
		seen[key].Count++
	}

	for _, log := range logs {
		f, err := os.Open(log)
		if err != nil {
			return nil, 0, err
		}

		var text io.Reader = f
		if strings.HasSuffix(log, ".gz") {
			text, err = gzip.NewReader(f)
			if err != nil {
				return nil, 0, fmt.Errorf("%s: %w", log, err)
			}
		}

		lines := bufio.NewScanner(text)
		for lines.Scan() {
			if m := query.FindStringSubmatch(lines.Text()); m != nil {
				lookups++
				askedBy[m[1]] = m[2]
				if longLabel.MatchString(m[1]) {
					add(lines.Text(), m[1], "may hide data in names")
				}
			} else if m := reply.FindStringSubmatch(lines.Text()); m != nil {
				ip, err := netip.ParseAddr(m[2])
				if err == nil && ip.IsPrivate() && !homeName.MatchString(m[1]) {
					add(lines.Text(), m[1], "leads into your network, to "+m[2])
				}
			}
		}

		f.Close()
		if err := lines.Err(); err != nil {
			return nil, 0, fmt.Errorf("%s: %w", log, err)
		}
	}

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

	if err := page.Execute(os.Stdout, map[string]any{"Found": found, "Lookups": lookups}); err != nil {
		fail(err)
	}
}

func fail(why any) {
	fmt.Fprintln(os.Stderr, why)
	os.Exit(1)
}
