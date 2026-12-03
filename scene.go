package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	minRoofGap	= 1
	maxRoofGap	= 3
	tailRows	= 1
)

type fileWatcher struct {
	path	string
	modTime	time.Time
	size	int64
	valid	bool
}

func newFileWatcher(path string) *fileWatcher {
	w := &fileWatcher{path: path}
	if info, err := os.Stat(path); err == nil {
		w.modTime = info.ModTime()
		w.size = info.Size()
		w.valid = true
	}
	return w
}

func (w *fileWatcher) changed() bool {
	info, err := os.Stat(w.path)
	if err != nil {
		return false
	}
	if !w.valid || !info.ModTime().Equal(w.modTime) || info.Size() != w.size {
		w.modTime = info.ModTime()
		w.size = info.Size()
		w.valid = true
		return true
	}
	return false
}

func buildScene(path string, width int) (base [][]cell, solid [][]bool, lineCount int, err error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, 0, err
	}

	text := strings.ReplaceAll(string(src), "\t", "    ")
	text = strings.ReplaceAll(text, "\r", "")
	trimmed := strings.TrimRight(text, "\n")

	var lines []string
	if trimmed != "" {
		lines = strings.Split(trimmed, "\n")
	}

	lineCount = len(lines)
	height := lineCount + 2 // row 0: rain spawns, last row: ground
	if height < 3 {
		height = 3
	}

	base = make([][]cell, height)
	solid = make([][]bool, height)
	for y := range base {
		base[y] = make([]cell, width)
		solid[y] = make([]bool, width)
		for x := range base[y] {
			base[y][x] = cell{r: ' '}
		}
	}

	numW := len(strconv.Itoa(max(lineCount, 1)))
	for i, line := range lines {
		y := i + 1
		x := 0
		put := func(r rune, color string) {
			w := runeWidth(r)
			if x+w <= width {
				base[y][x] = cell{r: r, color:color}
				solid[y][x] = r != ' '
				if w == 2 {
					base[y][x+1] = cell{skip: true}
					solid[y][x+1] = true
				}
			}
			x += w
		}
		for _, r := range fmt.Sprintf("%*d | ", numW, i+1) {
			put(r, colorGray)
		}
		for _, r := range line {
			put(r, "")
		}
	}

	for x := 0; x < width; x++ {
		base[height-1][x] = cell{r: '─', color: colorGray}
		solid[height-1][x] = true
	}

	return base, solid, lineCount, nil
}

func syncCatOnReload(cat *catActor, solid [][]bool) {
	if cat == nil || len(cat.idleFrames) == 0 {
		return
	}

	curX := int(math.Round(cat.x))
	curFloor := int(math.Round(cat.floor))

	// If teh cat is already moving, make sure its target is still valid.
	if cat.moving && !cat.isSpotValid(solid, cat.targetX, cat.targetFloor) {
		f := cat.currentFrame()
		if len(f.grid) > 0 {
			if nx, nf, ok := placeCat(solid, f.grid, f.tail); ok {
				cat.moveTo(nx, nf)
			}
		}
		return
	}
	
	if cat.isSpotValid(solid, curX, curFloor) {
		if rand.Float64() < 0.35 {
			f := cat.currentFrame()
			if len(f.grid) > 0 {
				if nx, nf, ok := placeCat(solid, f.grid, f.tail); ok {
					cat.moveTo(nx, nf)
				}
			}
		}
		return
	}

	// Current perch disappeared or got covered - find a new spot
	f := cat.currentFrame()
	if len(f.grid) > 0 {
		if nx, nf, ok := placeCat(solid, f.grid, f.tail); ok {
			cat.moveTo(nx, nf)
		}
	}
}

func placeCat(solid [][]bool, cat [][]cell, tail int) (bestX, bestFloor int, ok bool) {
	h, w := len(solid), len(solid[0])
	catH, catW := len(cat), len(cat[0])
	body := catH - tail
	if body <= 0 || h <= body+1 {
		return 0, 0, false
	}

	colHas := make([]bool, catW)
	var feet []int
	for i, row := range cat {
		for j, c := range row {
			if isBlank(c) {
				continue
			}
			if i < body {
				colHas[j] = true
			}
			if i == body-1 {
				feet = append(feet, j)
			}
		}
	}

	best := -1
	for f := h - 1; f > body; f-- {
		top := f - body
		for x := 0; x+catW <= w; x++ {
			free := true
			for y := max(top-minRoofGap, 0); y < f && free; y++ {
				for c := max(x-1, 0); c <= min(x+catW, w-1); c++ {
					if solid[y][c] {
						free = false
						break
					}
				}
			}
			if !free {
				continue
			}

			supported := 0
			for _, j := range feet {
				if solid[f][x+j] {
					supported++
				}
			}
			if len(feet) > 0 && supported*10 < len(feet)*8 {
				continue
			}

			roofed, closeness := 0, 0
			for j := 0; j < catW; j++ {
				if !colHas[j] {
					continue
				}
				for gap := minRoofGap; gap <= maxRoofGap && top-1-gap >= 0; gap++ {
					if solid[top-1-gap][x+j] {
						roofed++
						closeness += maxRoofGap - gap
						break
					}
				}
			}
			score := roofed*20 + closeness + rand.Intn(8)
			if f < h-1 {
				score += 10 // prefer a line of code over the ground
			}
			if score > best {
				best, bestX, bestFloor = score, x, f
			}
		}
	}
	return bestX, bestFloor, best >= 0
}