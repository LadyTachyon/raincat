package main

import (
	"math"
	"math/rand"
)

type catFrame struct {
	art		[]string
	tail	int
}

type parsedFrame struct {
	grid [][]cell
	tail int
}

type catVariant struct {
	name		string
	idleFrames	[]catFrame
	moveFrames	[]catFrame
}

type catActor struct {
	name		string
	idleFrames	[]parsedFrame
	moveFrames	[]parsedFrame
	x			float64
	floor		float64
	targetX		int
	targetFloor	int
	moving		bool
	facingLeft	bool
	frameIdx	int
	animTick	int
	wanderTimer	int
}

var catVariants = []catVariant {
	{
		name:		"sadcat",
		idleFrames: []catFrame{
			{
				tail:	1,
				art:	[]string{
					`       ／＞ ‾ フ       `,
					`       |  _  _|      `,
					`      ／'ミ_ xノ        `,
					`     /        |       `,
					`    /   ヽ    ﾉ       `,
					`    │    | | |       `,
					`／￣|    | | |   `,
					`| (￣ヽ＿ヽ_)_)    `,
					` ＼二つ              `,
				},
			},
		},
		moveFrames:	[]catFrame{
			{
				tail:	1,
				art:	[]string{
					`        ／＞ ‾ フ       `,
					`        |  _  _|      `,
					`       ／'ミ_ xノ        `,
					`      /       |       `,
					`     /   ヽ   ﾉ       `,
					`    │    | | |    `,
					`／￣|    / / /    `,
					`| (￣ヽ＿ヽ_)_)    `,
					` ＼二つ              `,
				},
			},
			{
				tail:	1,
				art:	[]string{
					`     ／＞ ‾ フ       `,
					`     |  _  _|      `,
					`    ／'ミ_ xノ        `,
					`    ﾉ       \       `,
					`   ﾉ   ヽ   |      `,
					`   \    | | |        `,
					`／￣|    \ \ \    `,
					`| (￣ヽ＿ヽ_)_)    `,
					` ＼二つ~             `,
				},
			},
			{
				tail:	1,
				art:	[]string{
					`       ／＞ ‾ フ       `,
					`       |  —  —|      `,
					`      ／'ミ_ xノ        `,
					`     /        |       `,
					`    /   ヽ    ﾉ       `,
					`    │    | | |       `,
					`／￣|    | | |   `,
					`| (￣ヽ＿ヽ_)_)    `,
					` ＼二つ~             `,
				},
			},
		},
	},
	{
		name:		"tallcat",
		idleFrames:	[]catFrame{
			{
				tail:	4,
				art:	[]string{
					`    /\___/\  `,
					`    )     (  `,
					`   =\     /= `,
					`     )   (   `,
					`    /     \  `,
					`    )     (  `,
					`   /       \ `,
					`   \       / `,
					`    \__ __/  `,
					`       ))    `,
					`      //     `,
					`     ((      `,
					`      \)     `,
				},
			},
			{
				tail:	4,
				art:	[]string{
					`    /\___/\  `,
					`    ) - - (  `,
					`   =\  ^  /= `,
					`     )   (   `,
					`    /     \  `,
					`    )     (  `,
					`   /       \ `,
					`   \       / `,
					`    \__ __/  `,
					`      ((     `,
					`       \\    `,
					`        ))   `,
					`       (/    `,
				},
			},
		},
	},
	{
		name:		"sleepycat",
		idleFrames:	[]catFrame{
			{
				tail:	0,
				art:	[]string{
					`      |\      _,,,---,,_       `,
					`      /,` + "`" + `.-'` + "`" + `'    -.  ;-;;,_ `,
					`     |,4-  ) )-,_. ,\ (  ` + "`" + `'-' `,
					`    '---''(_/--'  ` + "`" + `-'\_)       `,
				},
			},
			{
				tail:	0,
				art:	[]string{
					`   z  |\      _,,,---,,_       `,
					`      /,` + "`" + `.-'` + "`" + `'    -.  ;-;;,_ `,
					`     |,4-  ) )-,_. ,\ (  ` + "`" + `'-'~`,
					`    '---''(_/--'  ` + "`" + `-'\_)       `,
				},
			},
			{
				tail:	0,
				art:	[]string{
					`  zZ  |\      _,,,---,,_       `,
					`      /,` + "`" + `.-'` + "`" + `'    -.  ;-;;,_ `,
					`     |,4-  ) )-,_. ,\ (  ` + "`" + `'-' `,
					`    '---''(_/--'  ` + "`" + `-'\_)       `,
				},
			},
			{
				tail:	0,
				art:	[]string{
					` zZ                            `,
					`   z  |\      _,,,---,,_       `,
					`      /,` + "`" + `.-'` + "`" + `'    -.  ;-;;,_ `,
					`     |,4-  ) )-,_. ,\ (  ` + "`" + `'-' `,
					`    '---''(_/--'  ` + "`" + `-'\_)       `,
				},
			},
			{
				tail:	0,
				art:	[]string{
					` z                             `,
					`   z  |\      _,,,---,,_       `,
					`      /,` + "`" + `.-'` + "`" + `'    -.  ;-;;,_ `,
					`     |,4-  ) )-,_. ,\ (  ` + "`" + `'-' `,
					`    '---''(_/--'  ` + "`" + `-'\_)       `,
				},
			},
			{
				tail:	0,
				art:	[]string{
					`z                              `,
					`      |\      _,,,---,,_       `,
					`      /,` + "`" + `.-'` + "`" + `'    -.  ;-;;,_ `,
					`     |,4-  ) )-,_. ,\ (  ` + "`" + `'-' `,
					`    '---''(_/--'  ` + "`" + `-'\_)       `,
				},
			},
		},
	},
}

func parseFrames(frames []catFrame) []parsedFrame {
	out := make([]parsedFrame, 0, len(frames))
	for _, f := range frames {
		if len(f.art) == 0 {
			continue
		}
		out = append(out, parsedFrame{
			grid: parseArt(f.art),
			tail: f.tail,
		})
	}
	return out
}

func newcatActor(solid [][]bool) (*catActor, bool) {
	for _, idx := range rand.Perm(len(catVariants)) {
		v := catVariants[idx]
		idle := parseFrames(v.idleFrames)
		if len(idle) == 0 {
			continue
		}

		move := parseFrames(v.moveFrames)
		if len(move) == 0 {
			move = idle
		}

		x, floor, ok := placeCat(solid, idle[0].grid, idle[0].tail)
		if ok {
			return &catActor{
				name:			v.name,
				idleFrames:		idle,
				moveFrames:		move,
				x:				float64(x),
				floor:			float64(floor),
				targetX:		x,
				targetFloor:	floor,
				wanderTimer:	80 + rand.Intn(120),
			}, true
		}
	}
	return nil, false
}

func (c *catActor) currentFrame() parsedFrame {
	frames := c.idleFrames
	if c.moving {
		frames = c.moveFrames
	}
	if len(frames) == 0 {
		return parsedFrame{}
	}
	f := frames[c.frameIdx%len(frames)]
	if c.facingLeft {
		f.grid = mirrorSprite(f.grid)
	}
	return f
}

func (c *catActor) currentSprite() [][]cell {
	return c.currentFrame().grid
}

func (c *catActor) topRow() int {
	f := c.currentFrame()
	if len(f.grid) == 0 {
		return 0
	}
	return int(math.Round(c.floor)) - (len(f.grid) - f.tail)
}

func (c *catActor) moveTo(x, floor int) {
	if x == int(math.Round(c.x)) && floor == int(math.Round(c.floor)) {
		return
	}
	c.targetX = x
	c.targetFloor = floor
	c.moving = true
	c.frameIdx = 0
	c.animTick = 0
}

func (c *catActor) step(solid [][]bool) {
	c.animTick++
	animInterval := 7
	if c.moving {
		animInterval = 3
	}
	if c.animTick >= animInterval {
		c.animTick = 0
		c.frameIdx++
	}

	if c.moving {
		dx := float64(c.targetX) - c.x
		dy := float64(c.targetFloor) - c.floor

		if math.Abs(dx) > 0.05 {
			c.facingLeft = dx < 0
		}

		speedX := 0.65
		speedY := 0.55

		if math.Abs(dx) <= speedX {
			c.x = float64(c.targetX)
		} else if dx > 0 {
			c.x += speedX
		} else {
			c.x -= speedX
		}

		if math.Abs(dy) <= speedY {
			c.floor = float64(c.targetFloor)
		} else if dy > 0 {
			c.floor += speedY
		} else {
			c.floor -= speedY
		}

		if c.x == float64(c.targetX) && c.floor == float64(c.targetFloor) {
			c.moving = false
			c.frameIdx = 0
			c.wanderTimer = 90 + rand.Intn(140)
		}
		return
	}

	c.wanderTimer--
	if c.wanderTimer <= 0 {
		c.wanderTimer = 90 + rand.Intn(140)
		f := c.currentFrame()
		if len(f.grid) > 0 {
			if nx, nf, ok := placeCat(solid, f.grid, f.tail); ok {
				c.moveTo(nx, nf)
			}
		}
	}
}

func (c *catActor) isSpotValid(solid [][]bool, x, floor int) bool {
	baseFrame := c.idleFrames[0]
	sprite := baseFrame.grid
	h, w := len(solid), len(solid[0])
	catH, catW := len(sprite), len(sprite[0])
	body := catH - baseFrame.tail
	if body <= 0 || floor <= body || floor >= h || x < 0 || x+catW > w {
		return false
	}

	top := floor - body
	for y := max(top-minRoofGap, 0); y < floor; y++ {
		for col := max(x-1, 0); col <= min(x+catW, w-1); col++ {
			if solid[y][col] {
				return false
			}
		}
	}
	
	var feet []int
	for i, row := range sprite {
		if i == body-1 {
			for j, cellVal := range row {
				if !isBlank(cellVal) {
					feet = append(feet, j)
				}
			}
		}
	}
	if len(feet) == 0 {
		return true
	}

	supported := 0
	for _, j := range feet {
		if solid[floor][x+j] {
			supported++
		}
	}
	return supported*10 >= len(feet)*8
}

func mirrorSprite(sprite [][]cell) [][]cell {
	h := len(sprite)
	out := make([][]cell, h)
	for y := 0; y < h; y++ {
		w := len(sprite[y])
		row := make([]cell, w)
		for x := 0; x < w; x++ {
			src := sprite[y][w-1-x]
			src.r = mirrorRune(src.r)
			row[x]=src
		}
		out[y] = row
	}
	return out
}

func mirrorRune(r rune) rune {
	switch r {
	case '/':
		return '\\'
	case '\\':
		return '/'
	case '(':
		return ')'
	case ')':
		return '('
	case '[':
		return ']'
	case ']':
		return '['
	case '<':
		return '>'
	case '>':
		return '<'
	case '／':
		return '＼'
	case '＼':
		return '／'
	case '（':
		return '）'
	case '）':
		return '（'
	case '「':
		return '」'
	case '」':
		return '＇'
	default:
		return r
	}
}