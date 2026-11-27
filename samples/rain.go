package rain

import "math/rand"

type Drop struct {
	X, Y  int
	Speed int
}

type Splash struct {
	X, Y int
	TTL  int
}

const SplashLife = 3

type Rain struct {
	Width, Height int
	Solid         [][]bool
	Drops         []Drop
	Splashes      []Splash
}

func New(width, height int, solid [][]bool) *Rain {
	return &Rain{Width: width, Height: height, Solid: solid}
}

func (r *Rain) Spawn(chance float64) {
	for x := 0; x < r.Width; x++ {
		if rand.Float64() < chance {
			r.Drops = append(r.Drops, Drop{X: x, Y: 0, Speed: 1 + rand.Intn(2)})
		}
	}
}

func (r *Rain) Step() {
	alive := r.Drops[:0]
	for _, d := range r.Drops {
		hit := false
		for s := 0; s < d.Speed; s++ {
			if d.Y+1 >= r.Height || r.Solid[d.Y+1][d.X] {
				hit = true
				break
			}
			d.Y++
		}
		if hit {
			r.Splashes = append(r.Splashes, Splash{X: d.X, Y: d.Y, TTL: SplashLife})
		} else {
			alive = append(alive, d)
		}
	}
	r.Drops = alive
	r.fade()
}

func (r *Rain) fade() {
	live := r.Splashes[:0]
	for _, s := range r.Splashes {
		s.TTL--
		if s.TTL > 0 {
			live = append(live, s)
		}
	}
	r.Splashes = live
}