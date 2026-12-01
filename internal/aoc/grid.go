package aoc

// P is a 2D point. X is the column, Y is the row (Y grows downward).
type P struct{ X, Y int }

func (a P) Add(b P) P { return P{a.X + b.X, a.Y + b.Y} }

var (
	Up    = P{0, -1}
	Down  = P{0, 1}
	Left  = P{-1, 0}
	Right = P{1, 0}
	Dirs4 = []P{Up, Right, Down, Left}
	Dirs8 = []P{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}}
)

// Grid is a rectangular character grid.
type Grid struct {
	Cells [][]byte
	W, H  int
}

func ParseGrid(s string) Grid {
	lines := Lines(s)
	g := Grid{Cells: make([][]byte, len(lines)), H: len(lines)}
	for i, l := range lines {
		g.Cells[i] = []byte(l)
	}
	if g.H > 0 {
		g.W = len(g.Cells[0])
	}
	return g
}

func (g Grid) In(p P) bool     { return p.X >= 0 && p.Y >= 0 && p.X < g.W && p.Y < g.H }
func (g Grid) At(p P) byte     { return g.Cells[p.Y][p.X] }
func (g Grid) Set(p P, c byte) { g.Cells[p.Y][p.X] = c }

// Find returns the first cell matching c.
func (g Grid) Find(c byte) (P, bool) {
	for y, row := range g.Cells {
		for x, v := range row {
			if v == c {
				return P{x, y}, true
			}
		}
	}
	return P{}, false
}
