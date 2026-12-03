package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	path := "raincat.go"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	rows, cols := termSize()
	if cols <= 0 {
		cols = 100
	}
	width := cols

	watcher := newFileWatcher(path)
	base, solid, _, err := buildScene(path, width)
	if err != nil {
		fmt.Println("Could not read", path)
		return
	}
	height := len(base)

	cat, ok := newcatActor(solid)
	if !ok {
		fmt.Println("Couldn't find room for any cat; try a wider terminal.")
		return
	}

	session := beginTerminalSession()
	defer session.restore()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	keys := make(chan string, 16)
	go readKeys(keys)

	vp := newViewport(rows, height, cat.topRow(), len(cat.currentSprite()))
	rain := newRainSim(0.03)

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
				vp.top--
			case "down":
				vp.top++
			case "pgup":
				vp.top -= max(vp.height-2, 1)
			case "pgdn":
				vp.top += max(vp.height-2, 1)
			case "home":
				vp.top = 0
			case "end":
				vp.top = height
			case "cat":
				vp.centerOn(cat.topRow(), len(cat.currentSprite()), height)
			}
			vp.clamp(height)
		case <-ticker.C:
		}

		// Periodically check terminal height and file changes.
		if tick%4 == 0 {
			if watcher.changed() {
				if nextBase, nextSolid, _, err := buildScene(path, width); err == nil {
					base = nextBase
					solid = nextSolid
					height = len(base)
					syncCatOnReload(cat, solid)
					vp.updateRows(vp.rows, height)
				}
			}
		}

		if tick%15 == 0 {
			if r, _ := termSize(); r > 0 {
				vp.updateRows(r, height)
			}
		}

		cat.step(solid)
		rain.step(width, height, solid)

		frame := renderFrame(width, height, base, rain, cat, vp, path)
		fmt.Print(frame)
	}
}