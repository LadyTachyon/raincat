package main

import(
	"math/rand"
)

type drop struct {
	x, y, speed int
}

type splash struct {
	x, y, ttl int
}

type rainSim struct {
	drops		[]drop
	splashes	[]splash
	spawnP		float64
}

func newRainSim(spawnP float64) *rainSim {
	return &rainSim{spawnP: spawnP}
}

func (r *rainSim) step(width, height int, solid [][]bool) {
	if width <= 0 || height <= 0 || len(solid) == 0 {
		return
	}

	// Spawn new drops along the top row.
	for x := 0; x < width; x++ {
		if rand.Float64() < r.spawnP {
			r.drops = append(r.drops, drop{
				x:		x,
				y:		0,
				speed:	1 + rand.Intn(2),
			})
		}
	}

	// Advance drops and record splashes on impact
	alive := r.drops[:0]
	for _, d := range r.drops {
		if d.x < 0 || d.x >= width {
			continue
		}
		hit := false
		for s := 0; s < d.speed; s++ {
			nextY := d.y + 1
			if nextY >= height || (nextY >= 0 && nextY < len(solid) && d.x < len(solid[nextY]) && solid[nextY][d.x]) {
				hit = true
				break
			}
			d.y = nextY
		}
		if hit {
			if d.y >= 0 && d.y < height {
				r.splashes = append(r.splashes, splash{x: d.x, y: d.y, ttl: 3})
			}
		} else {
			alive = append(alive, d)
		}
	}
	r.drops = alive

	// Decay existing splashes
	liveSplashes := r.splashes[:0]
	for _, s := range r.splashes {
		s.ttl--
		if s.ttl > 0 {
			liveSplashes = append(liveSplashes, s)
		}
	}
	r.splashes = liveSplashes
}