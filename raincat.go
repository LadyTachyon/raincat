package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	minRoofGap = 1// blank rows required between the roof and the cat's head
	maxRoofGap = 3// roof must be at most this many rows above the cat's head
)

const (
	hideCursor  = "\033[?25l"
	showCursor  = "\033[?25h"
	altScreenOn = "\033[?1049h"
	altScreenOff = "\033[?1049l"
	moveTopLeft = "\033[H"
	clearLine   = "\033[K"

	colorCyan   = "\033[36m"
	colorYellow = "\033[33m"
	colorGray   = "\033[90m"
	colorReset  = "\033[0m"
)

type cell struct {
	r     rune
	color string
	skip  bool // second half of a double-width character
}

type drop struct{ x, y, speed int }
type splash struct{ x, y, ttl int }

type catVariant struct {
	art		[]string
	tail	int
}
var cats = []catVariant{
	{
		tail: 1,
		art: []string{
		`       ／＞ ‾ フ       `,
		`       |  _  _|      `,
		`      ／'ミ_xノ        `,
		`     /        |       `,
		`    /   ヽ    ﾉ       `,
		`    │    | | |       `,
		`／￣|    | | |   `,
		`| (￣ヽ＿ヽ_)_)    `,
		` ＼二つ              `,
		},
	},
	
	// {
	// 	tail: 4,
	// 	art: []string{
	// 	`    /\___/\  `,
    //     `    )     (  `,
    //     `   =\     /= `,
    //     `     )   (   `,
    //     `    /     \  `,
    //     `    )     (  `,
    //     `   /       \ `,
    //     `   \       / `,
    //     `    \__ __/  `,
    //     `       ))    `,
    //     `      //     `,
    //     `     ((      `,
    //     `      \)     `, 
	// 	},
	// },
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
	return !c.skip && (c.r == ' ' || c.r == '　')
}

func parseArt(art []string) [][]cell {
	rows := make([][]cell, len(art))
	w := 0
	for i, line := range art {
		for _, r := range strings.TrimRight(line, " ") {
			rows[i] = append(rows[i], cell{r: r})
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

func main() {
	rand.Seed(time.Now().UnixNano())
	path := "raincat.go"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Could not read", path)
		return
	}
	text := strings.ReplaceAll(string(src), "\t", "    ")
	text = strings.ReplaceAll(text, "\r", "")
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")

	_, cols := termSize()
	if cols == 0 {
		cols = 100
	}
	width := cols
	height := len(lines) + 2 // row 0: rain spawns, last row: ground

	// ---- Static scene: code + line numbers + ground ----
	base := make([][]cell, height)
	solid := make([][]bool, height)
	for y := range base {
		base[y] = make([]cell, width)
		solid[y] = make([]bool, width)
		for x := range base[y] {
			base[y][x] = cell{r: ' '}
		}
	}
	numW := len(strconv.Itoa(len(lines)))
	for i, line := range lines {
		y := i + 1
		x := 0
		put := func(r rune, color string) {
			w := runeWidth(r)
			if x+w <= width {
				base[y][x] = cell{r: r, color: color}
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
	for x := 0; x < width; x++ { // ground
		base[height-1][x] = cell{r: '─', color: colorGray}
		solid[height-1][x] = true
	}

	// ---- Place the cat (random variant, falling back to the others) ----
	var (
		cat      [][]cell
		tail     int
		catX     int
		catFloor int
		placed   bool
	)
	for _, i := range rand.Perm(len(cats)) {
		cat = parseArt(cats[i].art)
		tail = cats[i].tail
		var ok bool
		catX, catFloor, ok = placeCat(solid, cat, tail)
		if ok {
			placed = true
			break
		}
	}
	if !placed {
		fmt.Println("Couldn't find room for any cat; try a wider terminal.")
		return
	}
	catH := len(cat)
	catTop := catFloor - (catH - tail)
	for i, row := range cat {
		for j, c := range row {
			if !isBlank(c) {
				solid[catTop+i][catX+j] = true
			}
		}
	}

	// ---- Terminal setup: alternate screen + unbuffered keys ----
	savedTTY := ttyState()
	setTTY := func(args ...string) {
		c := exec.Command("stty", args...)
		c.Stdin = os.Stdin
		c.Run()
	}
	setTTY("-echo", "-icanon", "min", "1")
	fmt.Print(altScreenOn, hideCursor)
	defer func() {
		fmt.Print(showCursor, altScreenOff)
		if savedTTY != "" {
			setTTY(savedTTY)
		} else {
			setTTY("echo", "icanon")
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	keys := make(chan string, 16)
	go readKeys(keys)

	// ---- Viewport ----
	rows, _ := termSize()
	view := func() int {
		if rows <= 1 {
			return height
		}
		return min(rows-1, height) // last row is the status line
	}
	top := catTop - (view()-catH)/2
	clamp := func() { top = max(0, min(top, height-view())) }
	clamp()

	var drops []drop
	var splashes []splash
	ticker := time.NewTicker(60 * time.Millisecond)
	defer ticker.Stop()

	for tick := 0; ; tick++ {
		select {
		case <-sig:
			return
		case k := <-keys:
			switch k {
			case "q":
				return
			case "up":
				top--
			case "down":
				top++
			case "pgup":
				top -= view() - 2
			case "pgdn":
				top += view() - 2
			case "home":
				top = 0
			case "end":
				top = height
			case "cat":
				top = catTop - (view()-catH)/2
			}
			clamp()
		case <-ticker.C:
		}

		if tick%15 == 0 { // pick up window resizes (height only)
			if r, _ := termSize(); r != 0 {
				rows = r
				clamp()
			}
		}

		// spawn
		for x := 0; x < width; x++ {
			if rand.Float64() < 0.03 {
				drops = append(drops, drop{x: x, y: 0, speed: 1 + rand.Intn(2)})
			}
		}

		// move
		var alive []drop
		for _, d := range drops {
			hit := false
			for s := 0; s < d.speed; s++ {
				if d.y+1 >= height || solid[d.y+1][d.x] {
					hit = true
					break
				}
				d.y++
			}
			if hit {
				splashes = append(splashes, splash{d.x, d.y, 3})
			} else {
				alive = append(alive, d)
			}
		}
		drops = alive

		var liveSplashes []splash
		for _, s := range splashes {
			s.ttl--
			if s.ttl > 0 {
				liveSplashes = append(liveSplashes, s)
			}
		}
		splashes = liveSplashes

		// compose the full frame
		grid := make([][]cell, height)
		for y := range grid {
			grid[y] = append([]cell(nil), base[y]...)
		}
		for _, s := range splashes {
			ch := '.'
			if s.ttl == 1 {
				ch = ','
			}
			grid[s.y][s.x] = cell{r: ch, color: colorCyan}
		}
		for _, d := range drops {
			grid[d.y][d.x] = cell{r: '|', color: colorCyan}
		}
		for i, row := range cat {
			for j, c := range row {
				if isBlank(c) {
					continue
				}
				if c.skip {
					grid[catTop+i][catX+j] = cell{skip: true}
				} else {
					grid[catTop+i][catX+j] = cell{r: c.r, color: colorYellow}
				}
			}
		}

		// draw only the visible window
		var sb strings.Builder
		sb.WriteString(moveTopLeft)
		v := view()
		for y := top; y < top+v && y < height; y++ {
			if y > top {
				sb.WriteString("\r\n")
			}
			for _, c := range grid[y] {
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
		if v < height || rows > 1 {
			if rows > 1 {
				sb.WriteString("\r\n")
				sb.WriteString(colorGray)
				sb.WriteString(fmt.Sprintf("lines %d-%d/%d  ↑↓ PgUp/PgDn scroll  g/G top/bottom  c cat  q quit",
					top, min(top+v, height), height))
				sb.WriteString(colorReset + clearLine)
			}
		}
		fmt.Print(sb.String())
	}
}

// readKeys turns raw stdin bytes into simple key names.
func readKeys(out chan<- string) {
	buf := make([]byte, 8)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			return
		}
		b := buf[:n]
		var k string
		switch {
		case n >= 3 && b[0] == 27 && b[1] == '[':
			switch b[2] {
			case 'A':
				k = "up"
			case 'B':
				k = "down"
			case 'H':
				k = "home"
			case 'F':
				k = "end"
			case '5':
				k = "pgup"
			case '6':
				k = "pgdn"
			}
		case b[0] == 'k':
			k = "up"
		case b[0] == 'j':
			k = "down"
		case b[0] == ' ':
			k = "pgdn"
		case b[0] == 'b':
			k = "pgup"
		case b[0] == 'g':
			k = "home"
		case b[0] == 'G':
			k = "end"
		case b[0] == 'c':
			k = "cat"
		case b[0] == 'q':
			k = "q"
		}
		if k != "" {
			select {
			case out <- k:
			default:
			}
		}
	}
}

const tailRows = 1 // bottom rows of the art that hang below the feet and may overlap code

func placeCat(solid [][]bool, cat [][]cell, tailRows int) (bestX, bestFloor int, ok bool) {
	h, w := len(solid), len(solid[0])
	catH, catW := len(cat), len(cat[0])
	body := catH - tailRows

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
			if supported*10 < len(feet)*8 {
				continue
			}

			// A column is roofed only if code sits within maxRoofGap rows
			// above the cat's head; closer roofs score higher.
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
			score := roofed*20 + closeness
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

func termSize() (rows, cols int) {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return 0, 0
	}
	fmt.Sscanf(string(out), "%d %d", &rows, &cols)
	return
}

// ttyState saves the current terminal settings so they can be restored on exit.
func ttyState() string {
	cmd := exec.Command("stty", "-g")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}