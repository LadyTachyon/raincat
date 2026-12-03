package main

import (
	"strings"
)

const (
	hideCursor   = "\033[?25l"
	showCursor   = "\033[?25h"
	altScreenOn  = "\033[?1049h"
	altScreenOff = "\033[?1049l"
	moveTopLeft  = "\033[H"
	clearLine    = "\033[K"

	colorCyan   = "\033[36m"
	colorYellow = "\033[33m"
	colorGray   = "\033[90m"
	colorReset  = "\033[0m"
)

type cell struct {
	r		rune
	color	string
	skip	bool
}

func runeWidth(r rune) int {
	switch {
	case r >= 0x1100 && r <= 0x115F,
		r >= 0x2E80 && r <= 0xA4CF,
		r >= 0xAC00 && r <= 0xD7A3,
		r >= 0xF900 && r <= 0xFAFF,
		r >= 0xFE30 && r <= 0xFE6F,
		r >= 0xFF00 && r <= 0xFF60,
		r >= 0xFFE0 && r <= 0xFFE6:
		return 2
	}
	return 1
}

func isBlank(c cell) bool {
	return !c.skip && c.r == ' '
}

func parseArt(art []string) [][]cell {
	rows := make([][]cell, len(art))
	w := 0
	for i, line := range art {
		for _, r := range strings.TrimRight(line, " ") {
			rows[i] = append(rows[i], cell {r: r})
			if runeWidth(r) == 2 {
				rows[i] = append(rows[i], cell{skip: true})
			}
		}
		w = max(w, len(rows[i]))
	}
	for i := range rows {
		for len(rows[i]) < w {
			rows[i] = append(rows[i], cell{r: ' '})
		}
	}
	return rows
}