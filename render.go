package main

import (
	"fmt"
	"math"
	"strings"
)

type viewport struct {
	top		int
	height	int
	rows	int
}

func newViewport(rows, sceneHeight, catTop, catH int) *viewport {
	v := &viewport{rows: rows, height: sceneHeight}
	v.updateRows(rows, sceneHeight)
	v.centerOn(catTop, catH, sceneHeight)
	return v
}

func (v *viewport) updateRows(rows, sceneHeight int) {
	if rows > 0 {
		v.rows = rows
	}
	if v.rows <= 1 {
		v.height = sceneHeight
	} else {
		v.height = min(v.rows-1, sceneHeight) // reserve last row for status line
	}
	v.clamp(sceneHeight)
}

func (v *viewport) clamp(sceneHeight int) {
	if v.height >= sceneHeight {
		v.top = 0
		return
	}
	v.top = max(0, min(v.top, sceneHeight-v.height))
}

func (v *viewport) centerOn(catTop, catH, sceneHeight int) {
	v.top = catTop - (v.height-catH)/2
	v.clamp(sceneHeight)
}

func renderFrame(
	width, height int,
	base [][]cell,
	r *rainSim,
	cat *catActor,
	vp *viewport,
	watchPath string,
) string {
	grid := make([][]cell, height)
	for y := 0; y < height; y++ {
		grid[y] = make([]cell, width)
		if y < len(base) {
			copy(grid[y], base[y])
		} else {
			for x := 0; x < width; x++ {
				grid[y][x] = cell{r: ' '}
			}
		}
	}

	if r != nil {
		for _, s := range r.splashes {
			if s.y >= 0 && s.y < height && s.x >= 0 && s.x < width {
				ch := '.'
				if s.ttl == 1 {
					ch = ','
				}
				grid[s.y][s.x] = cell{r: ch, color: colorCyan}
			}
		}
		for _, d := range r.drops {
			if d.y >= 0 && d.y < height && d.x >= 0 && d.x < width {
				grid[d.y][d.x] = cell {r: '|', color: colorCyan}
			}
		}
	}

	if cat != nil {
		sprite := cat.currentSprite()
		if len(sprite) > 0 {
			top := cat.topRow()
			left := int(math.Round(cat.x))
			for i, row := range sprite {
				y := top + i
				if y < 0 || y >= height {
					continue
				}
				for j, c := range row {
					x := left + j
					if x < 0 || x >= width {
						continue
					}
					if isBlank(c) {
						continue
					}
					if c.skip {
						grid[y][x] = cell{skip: true}
					} else {
						grid[y][x] = cell{r: c.r, color: colorYellow}
					}
				}
			}
		}
	}

	var sb strings.Builder
	sb.WriteString(moveTopLeft)
	endY := min(vp.top+vp.height, height)
	for y := vp.top; y < endY; y++ {
		if y > vp.top {
			sb.WriteString("\r\n")
		}
		for x := 0; x < len(grid[y]); x++ {
			c := grid[y][x]
			if c.skip {
				continue
			}
			if c.color != "" {
				sb.WriteString(c.color)
				sb.WriteRune(c.r)
				sb.WriteString(colorReset)
			} else {
				sb.WriteRune(c.r)
			}
		}
		sb.WriteString(clearLine)
	}

	if vp.rows > 1 {
		sb.WriteString("\r\n")
		sb.WriteString(colorGray)
		catName := ""
		if cat != nil {
			catName = fmt.Sprintf("  [%s]", cat.name)
		}
		sb.WriteString(fmt.Sprintf(
			"watching %s%s  lines %d-%d/%d  ↑↓ PgUp/PgDn scroll  g/G top/bottom  c cat  q quit",
			watchPath, catName, vp.top, endY, height,
		))
		sb.WriteString(colorReset + clearLine)
	}

	return sb.String()
}