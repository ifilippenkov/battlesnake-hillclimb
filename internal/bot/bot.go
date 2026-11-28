// Package bot contains an original heuristic and a bounded simultaneous search.
package bot

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"time"

	"github.com/ifilippenkov/battlesnake-hillclimb/internal/game"
)

type Weights struct {
	Territory float64 `json:"territory"`
	Space     float64 `json:"space"`
	Length    float64 `json:"length"`
	Growth    float64 `json:"growth"`
	Food      float64 `json:"food"`
	Health    float64 `json:"health"`
	Trap      float64 `json:"trap"`
	Mobility  float64 `json:"mobility"`
	Center    float64 `json:"center"`
}

func DefaultWeights() Weights {
	return Weights{Territory: 3.0, Space: 1.2, Length: 18, Growth: 28, Food: 8, Health: 0.35, Trap: 55, Mobility: 9, Center: 0.3}
}
func LoadWeights(path string) (Weights, error) {
	w := DefaultWeights()
	if path == "" {
		return w, nil
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return w, e
	}
	if e = json.Unmarshal(b, &w); e != nil {
		return w, e
	}
	for _, v := range []float64{w.Territory, w.Space, w.Length, w.Growth, w.Food, w.Health, w.Trap, w.Mobility, w.Center} {
		if v < 0 || v > 1000 {
			return w, fmt.Errorf("weights must be between 0 and 1000")
		}
	}
	return w, nil
}

type Config struct {
	Weights            Weights
	Budget             time.Duration
	MaxNodes, MaxDepth int
	FixedNodes         bool
}

func DefaultConfig() Config {
	return Config{Weights: DefaultWeights(), Budget: 45 * time.Millisecond, MaxNodes: 18000, MaxDepth: 8}
}

type Result struct {
	Move      game.Move `json:"move_index"`
	Nodes     int       `json:"nodes"`
	Depth     int       `json:"depth"`
	Score     float64   `json:"score"`
	ElapsedMS float64   `json:"elapsed_ms"`
}
type search struct {
	cfg      Config
	deadline time.Time
	nodes    int
	aborted  bool
}

const infinity = 1e12

func Choose(s game.State, me int, cfg Config) Result {
	start := time.Now()
	if cfg.MaxNodes <= 0 {
		cfg.MaxNodes = 18000
	}
	if cfg.MaxDepth <= 0 {
		cfg.MaxDepth = 8
	}
	if cfg.Budget <= 0 {
		cfg.Budget = 45 * time.Millisecond
	}
	ctx := search{cfg: cfg, deadline: start.Add(cfg.Budget)}
	moves := s.LegalMoves(me)
	if len(moves) == 0 {
		return Result{Move: game.Up, Score: -1e6, ElapsedMS: float64(time.Since(start).Microseconds()) / 1000}
	}
	// A fully evaluated one-ply fallback is always retained. No interrupted
	// deeper iteration is allowed to replace the last completed decision.
	best := Result{Move: moves[0], Score: -infinity}
	for _, m := range moves {
		v := ctx.action(s, me, m, 1, -infinity)
		if v > best.Score {
			best.Move = m
			best.Score = v
		}
	}
	best.Depth = 1
	for depth := 2; depth <= cfg.MaxDepth; depth++ {
		if ctx.stop() || len(moves) == 1 {
			break
		}
		ordered := append([]game.Move(nil), moves...)
		sort.SliceStable(ordered, func(i, j int) bool { return ordered[i] == best.Move && ordered[j] != best.Move })
		iteration := Result{Move: best.Move, Score: -infinity, Depth: depth}
		for _, m := range ordered {
			v := ctx.action(s, me, m, depth, iteration.Score)
			if ctx.aborted {
				break
			}
			if v > iteration.Score {
				iteration.Move = m
				iteration.Score = v
			}
		}
		if ctx.aborted {
			break
		}
		best = iteration
		if best.Score > 800000 || best.Score < -800000 {
			break
		}
	}
	best.Nodes = ctx.nodes
	best.ElapsedMS = float64(time.Since(start).Microseconds()) / 1000
	return best
}
func (c *search) stop() bool {
	if c.nodes >= c.cfg.MaxNodes || (!c.cfg.FixedNodes && time.Now().After(c.deadline)) {
		c.aborted = true
		return true
	}
	return false
}
func (c *search) node(s game.State, me, depth int) float64 {
	c.nodes++
	if !s.Snakes[me].Alive {
		if s.AliveCount() == 0 {
			return -300000 + float64(s.Turn)
		}
		return -1000000 + float64(s.Turn)
	}
	if len(s.Snakes) > 1 && s.AliveCount() == 1 {
		return 1000000 - float64(s.Turn)
	}
	if depth <= 0 || c.stop() {
		return Evaluate(s, me, c.cfg.Weights)
	}
	moves := s.LegalMoves(me)
	if len(moves) == 0 {
		return -999000 + float64(s.Turn)
	}
	best := -infinity
	for _, m := range moves {
		value := c.action(s, me, m, depth, best)
		if c.aborted {
			return best
		}
		if value > best {
			best = value
		}
	}
	return best
}
func (c *search) action(s game.State, me int, move game.Move, depth int, alpha float64) float64 {
	joint := make([]game.Move, len(s.Snakes))
	joint[me] = move
	// Enumerate all simultaneous opponent responses in duels. In FFA the
	// nearest two threats are expanded; remaining snakes use the safe heuristic.
	var opponents []int
	for i, x := range s.Snakes {
		if i != me && x.Alive {
			opponents = append(opponents, i)
		}
	}
	sort.SliceStable(opponents, func(i, j int) bool {
		return game.Distance(s.Snakes[opponents[i]].Body[0], s.Snakes[me].Body[0]) < game.Distance(s.Snakes[opponents[j]].Body[0], s.Snakes[me].Body[0])
	})
	if len(opponents) > 2 {
		for _, i := range opponents[2:] {
			joint[i] = Greedy(s, i, c.cfg.Weights)
		}
		opponents = opponents[:2]
	}
	worst := infinity
	var visit func(int)
	visit = func(at int) {
		if at == len(opponents) {
			v := c.node(s.Step(joint), me, depth-1)
			if v < worst {
				worst = v
			}
			return
		}
		i := opponents[at]
		options := s.LegalMoves(i)
		if len(options) == 0 {
			options = []game.Move{game.Up}
		}
		for _, m := range options {
			joint[i] = m
			visit(at + 1)
			if worst <= alpha || c.aborted {
				break
			}
		}
	}
	visit(0)
	return worst
}

type reach struct {
	dist [625]int16
	area int
	food int
	safe int
}

func reachable(s game.State, me int) reach {
	r := reach{food: 1000}
	for i := range r.dist {
		r.dist[i] = -1
	}
	var release [625]int16
	for _, x := range s.Snakes {
		if !x.Alive {
			continue
		}
		for k, p := range x.Body {
			t := len(x.Body) - 1 - k
			if s.Mode == "constrictor" && k < len(x.Body)-1 {
				t = 30000
			}
			if t < 0 {
				t = 0
			}
			cell := s.Cell(p)
			if int(release[cell]) < t {
				release[cell] = int16(t)
			}
		}
	}
	var hazards [625]int16
	for _, p := range s.Hazards {
		hazards[s.Cell(p)] += int16(s.HazardDamage)
	}
	var queue [625]int
	head := s.Snakes[me].Body[0]
	start := s.Cell(head)
	r.dist[start] = 0
	queue[0] = start
	tail := 1
	for at := 0; at < tail; at++ {
		cell := queue[at]
		p := game.Point{X: cell % s.Width, Y: cell / s.Width}
		d := int(r.dist[cell])
		r.area++
		if hazards[cell] == 0 {
			r.safe++
		}
		if game.Contains(s.Food, p) && d < r.food {
			r.food = d
		}
		for _, m := range game.Moves {
			q := game.Add(p, m)
			if !s.Inside(q) {
				continue
			}
			n := s.Cell(q)
			if r.dist[n] >= 0 || int(release[n]) > d+1 {
				continue
			}
			// Avoid treating a lethal hazard corridor as accessible territory.
			if hazards[n] > 0 && !game.Contains(s.Food, q) && int(hazards[n])+d+1 >= s.Snakes[me].Health {
				continue
			}
			r.dist[n] = int16(d + 1)
			queue[tail] = n
			tail++
		}
	}
	return r
}
func Evaluate(s game.State, me int, w Weights) float64 {
	x := s.Snakes[me]
	if !x.Alive {
		return -1e6
	}
	r := reachable(s, me)
	space := r.area
	if s.Mode == "royale" {
		space = r.safe + (r.area-r.safe)/4
	}
	score := w.Space*float64(space) + w.Health*float64(x.Health) + w.Mobility*float64(len(s.LegalMoves(me)))
	// Eating must improve the position even when the nearest target disappears
	// and the length advantage is already beyond its head-to-head safety cap.
	// Absolute growth is not an objective in Constrictor, where it is automatic.
	if s.Mode != "constrictor" {
		score += w.Growth * float64(len(x.Body))
	}
	need := len(x.Body) + 3
	if s.Mode == "constrictor" {
		need = len(x.Body) + 8
	}
	if r.area < need {
		score -= w.Trap * float64(need-r.area)
	}
	if r.food < 1000 && s.Mode != "constrictor" {
		urgency := 1.0
		if x.Health < 45 {
			urgency += float64(45-x.Health) / 10
		}
		// Linear distance made eating look bad whenever the next food was far
		// away. A logarithmic potential preserves a useful approach gradient
		// without overpowering the concrete benefit of consuming the target.
		score -= w.Food * urgency * math.Log1p(float64(r.food))
		if r.food >= x.Health {
			score -= 15000
		}
	} else if s.Mode != "constrictor" {
		score -= float64(100-x.Health) * 3
	}
	maxOther := 0
	var enemies []reach
	var lengths []int
	for i, y := range s.Snakes {
		if i == me || !y.Alive {
			continue
		}
		if len(y.Body) > maxOther {
			maxOther = len(y.Body)
		}
		enemies = append(enemies, reachable(s, i))
		lengths = append(lengths, len(y.Body))
	}
	adv := len(x.Body) - maxOther
	if adv > 6 {
		adv = 6
	}
	if adv < -10 {
		adv = -10
	}
	if len(enemies) > 0 {
		score += w.Length * float64(adv)
	}
	territory := 0
	for cell := 0; cell < s.Width*s.Height; cell++ {
		ours := r.dist[cell]
		if ours < 0 {
			continue
		}
		won := true
		for i, other := range enemies {
			d := other.dist[cell]
			if d >= 0 && (d < ours || (d == ours && lengths[i] >= len(x.Body))) {
				won = false
				break
			}
		}
		if won {
			territory++
		}
	}
	score += w.Territory * float64(territory)
	center := game.Point{X: s.Width / 2, Y: s.Height / 2}
	score -= w.Center * float64(game.Distance(x.Body[0], center))
	return score
}

// Greedy is the inexpensive emergency policy and one of the local opponents.
func Greedy(s game.State, me int, w Weights) game.Move {
	moves := s.LegalMoves(me)
	if len(moves) == 0 {
		return game.Up
	}
	best := moves[0]
	value := -infinity
	for _, m := range moves {
		joint := make([]game.Move, len(s.Snakes))
		joint[me] = m
		for i, x := range s.Snakes {
			if i == me || !x.Alive {
				continue
			}
			opts := s.LegalMoves(i)
			if len(opts) > 0 {
				joint[i] = opts[0]
			}
		}
		n := s.Step(joint)
		v := Evaluate(n, me, w)
		p := game.Add(s.Snakes[me].Body[0], m)
		for i, y := range s.Snakes {
			if i == me || !y.Alive {
				continue
			}
			for _, om := range s.LegalMoves(i) {
				if game.Add(y.Body[0], om) == p {
					length := len(y.Body)
					if game.Contains(s.Food, p) {
						length++
					}
					ourLen := len(s.Snakes[me].Body)
					if game.Contains(s.Food, p) {
						ourLen++
					}
					if length >= ourLen {
						v -= 200000
					}
				}
			}
		}
		if v > value {
			value = v
			best = m
		}
	}
	return best
}
