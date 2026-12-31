package main

import (
	"fmt"
	"time"
)

const maxClockError = 7 * 24 * time.Hour

func dateOf(lineTime string, fileSaved time.Time) time.Time {
	newest := fileSaved.Add(maxClockError)
	date, err := time.Parse("2006 Jan _2 15:04:05", fmt.Sprintf("%d %s", newest.Year(), lineTime))
	if err != nil {
		return fileSaved
	}

	if date.After(newest) {
		return date.AddDate(-1, 0, 0)
	}

	return date
}
