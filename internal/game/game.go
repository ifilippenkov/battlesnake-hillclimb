// Package game implements the deterministic part of simultaneous Battlesnake turns.
// Future random food and Royale shrink events are deliberately not predicted.
package game

import (
	"encoding/json"
	"errors"
)

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}
type Snake struct {
	ID     string  `json:"id"`
	Name   string  `json:"name,omitempty"`
	Health int     `json:"health"`
	Body   []Point `json:"body"`
	Alive  bool    `json:"-"`
	Cause  string  `json:"-"`
}
type Settings struct {
	FoodSpawnChance int `json:"foodSpawnChance"`
	MinimumFood     int `json:"minimumFood"`
	HazardDamage    int `json:"hazardDamagePerTurn"`
	Royale          struct {
		ShrinkEvery int `json:"shrinkEveryNTurns"`
	} `json:"royale"`
}
type Request struct {
	Game struct {
		ID      string `json:"id"`
		Timeout int    `json:"timeout"`
		Map     string `json:"map"`
		Ruleset struct {
			Name     string   `json:"name"`
			Version  string   `json:"version"`
			Settings Settings `json:"settings"`
		} `json:"ruleset"`
	} `json:"game"`
	Turn  int `json:"turn"`
	Board struct {
		Width   int     `json:"width"`
		Height  int     `json:"height"`
		Food    []Point `json:"food"`
		Hazards []Point `json:"hazards"`
		Snakes  []Snake `json:"snakes"`
	} `json:"board"`
	You Snake `json:"you"`
}
type State struct {
	Width, Height, Turn int
	Food                []Point
	Hazards             []Point
	Snakes              []Snake
	Mode                string
	HazardDamage        int
	ShrinkEvery         int
}
type Move uint8

const (
	Up Move = iota
	Down
	Left
	Right
)

var Moves = [...]Move{Up, Down, Left, Right}
var Delta = [...]Point{{0, 1}, {0, -1}, {-1, 0}, {1, 0}}

func (m Move) String() string {
	if m > Right {
		return "up"
	}
	return [...]string{"up", "down", "left", "right"}[m]
}
func ParseMove(s string) (Move, error) {
	for _, m := range Moves {
		if m.String() == s {
			return m, nil
		}
	}
	return Up, errors.New("invalid move")
}
func Add(p Point, m Move) Point     { d := Delta[m]; return Point{p.X + d.X, p.Y + d.Y} }
func (s State) Inside(p Point) bool { return p.X >= 0 && p.Y >= 0 && p.X < s.Width && p.Y < s.Height }
func Contains(ps []Point, p Point) bool {
	for _, q := range ps {
		if p == q {
			return true
		}
	}
	return false
}
func (s State) Cell(p Point) int { return p.Y*s.Width + p.X }
func Distance(a, b Point) int    { return abs(a.X-b.X) + abs(a.Y-b.Y) }
func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func FromRequest(r Request) (State, int, error) {
	if r.Board.Width < 2 || r.Board.Height < 2 || r.Board.Width > 25 || r.Board.Height > 25 || len(r.Board.Snakes) == 0 || len(r.Board.Snakes) > 16 {
		return State{}, 0, errors.New("unsupported board dimensions or snake count")
	}
	s := State{Width: r.Board.Width, Height: r.Board.Height, Turn: r.Turn, Food: r.Board.Food, Hazards: r.Board.Hazards, Snakes: append([]Snake(nil), r.Board.Snakes...), Mode: r.Game.Ruleset.Name, HazardDamage: r.Game.Ruleset.Settings.HazardDamage, ShrinkEvery: r.Game.Ruleset.Settings.Royale.ShrinkEvery}
	if s.Mode == "" {
		s.Mode = "standard"
	}
	if s.Mode != "standard" && s.Mode != "royale" && s.Mode != "constrictor" {
		return State{}, 0, errors.New("unsupported ruleset")
	}
	me := -1
	for i := range s.Snakes {
		x := &s.Snakes[i]
		if len(x.Body) == 0 || len(x.Body) > 2048 || x.Health < 0 || x.Health > 100 {
			return State{}, 0, errors.New("invalid snake")
		}
		for _, p := range x.Body {
			if !s.Inside(p) {
				return State{}, 0, errors.New("body out of bounds")
			}
		}
		x.Alive = x.Health > 0
		if x.ID == r.You.ID {
			me = i
		}
	}
	for _, p := range append(append([]Point(nil), s.Food...), s.Hazards...) {
		if !s.Inside(p) {
			return State{}, 0, errors.New("food or hazard out of bounds")
		}
	}
	if me < 0 || !s.Snakes[me].Alive {
		return State{}, 0, errors.New("your live snake is missing")
	}
	return s, me, nil
}

// LegalMoves removes certain wall/body deaths. Head-to-head risks are handled
// by simultaneous simulation. The old tail vacates even on a food turn; eating
// duplicates the NEW tail, as in the official movement/feed stage ordering.
func (s State) LegalMoves(who int) []Move {
	if !s.Snakes[who].Alive {
		return nil
	}
	result := make([]Move, 0, 4)
	for _, m := range Moves {
		p := Add(s.Snakes[who].Body[0], m)
		if !s.Inside(p) {
			continue
		}
		blocked := false
		for _, other := range s.Snakes {
			if !other.Alive {
				continue
			}
			for _, q := range other.Body[:len(other.Body)-1] {
				if p == q {
					blocked = true
					break
				}
			}
			if blocked {
				break
			}
		}
		if !blocked {
			result = append(result, m)
		}
	}
	return result
}

func (s State) AliveCount() int {
	n := 0
	for _, x := range s.Snakes {
		if x.Alive {
			n++
		}
	}
	return n
}

func (s State) Step(moves []Move) State {
	n := s
	n.Turn++
	n.Snakes = append([]Snake(nil), s.Snakes...)
	eaten := make(map[Point]bool)
	// Move, decrease health, apply hazards, then feed all eligible snakes.
	for i, old := range s.Snakes {
		if !old.Alive {
			continue
		}
		x := &n.Snakes[i]
		m := Up
		if i < len(moves) {
			m = moves[i]
		}
		x.Body = make([]Point, len(old.Body), len(old.Body)+1)
		x.Body[0] = Add(old.Body[0], m)
		copy(x.Body[1:], old.Body[:len(old.Body)-1])
		x.Health--
		food := Contains(s.Food, x.Body[0])
		if !food {
			for _, h := range s.Hazards {
				if h == x.Body[0] {
					x.Health -= s.HazardDamage
					if x.Health <= 0 {
						x.Alive = false
						x.Cause = "hazard"
						break
					}
				}
			}
		}
		if food && x.Alive {
			x.Health = 100
			x.Body = append(x.Body, x.Body[len(x.Body)-1])
			eaten[x.Body[0]] = true
		}
		if x.Health <= 0 {
			x.Alive = false
			if x.Cause == "" {
				x.Cause = "starvation"
			}
		}
		if !n.Inside(x.Body[0]) {
			x.Alive = false
			x.Cause = "wall"
		}
	}
	if len(eaten) > 0 {
		n.Food = make([]Point, 0, len(s.Food))
		for _, p := range s.Food {
			if !eaten[p] {
				n.Food = append(n.Food, p)
			}
		}
	}
	// Collision decisions are simultaneous. A snake marked for a body collision
	// still participates in this stage, unlike a previously starved snake.
	causes := make([]string, len(n.Snakes))
	for i, x := range n.Snakes {
		if !x.Alive {
			continue
		}
		for j, y := range n.Snakes {
			if !y.Alive {
				continue
			}
			if Contains(y.Body[1:], x.Body[0]) {
				causes[i] = "body"
				break
			}
			if i != j && x.Body[0] == y.Body[0] && len(x.Body) <= len(y.Body) {
				causes[i] = "head-to-head"
			}
		}
	}
	for i, c := range causes {
		if c != "" {
			n.Snakes[i].Alive = false
			n.Snakes[i].Cause = c
		}
	}
	if n.Mode == "constrictor" {
		for i := range n.Snakes {
			x := &n.Snakes[i]
			if !x.Alive {
				continue
			}
			x.Health = 100
			if len(x.Body) > 1 && x.Body[len(x.Body)-1] != x.Body[len(x.Body)-2] {
				x.Body = append(x.Body, x.Body[len(x.Body)-1])
			}
		}
		n.Food = nil
	}
	return n
}

func (s State) Request(me int) Request {
	r := Request{Turn: s.Turn, You: s.Snakes[me]}
	r.Game.ID = "local"
	r.Game.Timeout = 500
	r.Game.Map = s.Mode
	r.Game.Ruleset.Name = s.Mode
	r.Game.Ruleset.Version = "local"
	r.Game.Ruleset.Settings.HazardDamage = s.HazardDamage
	r.Game.Ruleset.Settings.Royale.ShrinkEvery = s.ShrinkEvery
	r.Board.Width = s.Width
	r.Board.Height = s.Height
	r.Board.Food = s.Food
	r.Board.Hazards = s.Hazards
	for _, x := range s.Snakes {
		if x.Alive {
			r.Board.Snakes = append(r.Board.Snakes, x)
		}
	}
	return r
}

// WireRequest includes head/length fields for interoperability with external bots.
func (s State) WireRequest(me int) ([]byte, error) {
	b, e := json.Marshal(s.Request(me))
	if e != nil {
		return nil, e
	}
	var v map[string]any
	if e = json.Unmarshal(b, &v); e != nil {
		return nil, e
	}
	decorate := func(x map[string]any) {
		body := x["body"].([]any)
		x["head"] = body[0]
		x["length"] = len(body)
		x["latency"] = "0"
		x["shout"] = ""
		x["squad"] = ""
	}
	decorate(v["you"].(map[string]any))
	for _, x := range v["board"].(map[string]any)["snakes"].([]any) {
		decorate(x.(map[string]any))
	}
	return json.Marshal(v)
}
