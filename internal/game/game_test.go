package game

import "testing"

func snake(id string, health int, ps ...Point) Snake {
	return Snake{ID: id, Health: health, Body: ps, Alive: true}
}
func board(xs ...Snake) State {
	return State{Width: 11, Height: 11, Mode: "standard", HazardDamage: 14, Snakes: xs}
}
func has(ms []Move, m Move) bool {
	for _, x := range ms {
		if x == m {
			return true
		}
	}
	return false
}

func TestHeadToHeadSimultaneous(t *testing.T) {
	for _, tc := range []struct {
		name         string
		extra        bool
		food         bool
		want0, want1 bool
	}{
		{"equal", false, false, false, false}, {"longer wins", true, false, true, false}, {"both eat before collision", true, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := snake("a", 100, Point{4, 5}, Point{3, 5}, Point{2, 5})
			if tc.extra {
				a.Body = append(a.Body, Point{1, 5})
			}
			s := board(a, snake("b", 100, Point{6, 5}, Point{7, 5}, Point{8, 5}))
			if tc.food {
				s.Food = []Point{{5, 5}}
			}
			n := s.Step([]Move{Right, Left})
			if n.Snakes[0].Alive != tc.want0 || n.Snakes[1].Alive != tc.want1 {
				t.Fatalf("wrong collision: %+v", n.Snakes)
			}
		})
	}
}
func TestTailVacatesOnFoodTurn(t *testing.T) {
	s := board(snake("a", 80, Point{2, 2}, Point{2, 1}, Point{1, 1}, Point{1, 2}))
	s.Food = []Point{{1, 2}}
	if !has(s.LegalMoves(0), Left) {
		t.Fatal("old tail must vacate")
	}
	n := s.Step([]Move{Left})
	x := n.Snakes[0]
	if !x.Alive || len(x.Body) != 5 || x.Body[3] != (Point{1, 1}) || x.Body[4] != (Point{1, 1}) || x.Health != 100 {
		t.Fatalf("eating must duplicate new tail: %+v", x)
	}
	if len(s.Snakes[0].Body) != 4 || len(s.Food) != 1 {
		t.Fatal("Step mutated its input")
	}
}
func TestStackedTailDoesNotVacate(t *testing.T) {
	s := board(snake("a", 80, Point{2, 2}, Point{2, 1}, Point{1, 1}, Point{1, 2}, Point{1, 2}))
	if has(s.LegalMoves(0), Left) {
		t.Fatal("duplicated tail is occupied")
	}
	if s.Step([]Move{Left}).Snakes[0].Alive {
		t.Fatal("duplicated tail collision must kill")
	}
}
func TestHeadSwapKillsBoth(t *testing.T) {
	s := board(snake("a", 100, Point{4, 4}, Point{3, 4}, Point{2, 4}), snake("b", 100, Point{5, 4}, Point{6, 4}, Point{7, 4}))
	n := s.Step([]Move{Right, Left})
	if n.AliveCount() != 0 {
		t.Fatal("head swap should collide with the new bodies")
	}
}
func TestHealthFoodAndHazards(t *testing.T) {
	for _, tc := range []struct {
		name         string
		health       int
		food, hazard bool
		alive        bool
		want         int
	}{
		{"last health eats", 1, true, false, true, 100}, {"starves", 1, false, false, false, 0},
		{"food overrides hazard", 1, true, true, true, 100}, {"hazard kills", 15, false, true, false, 0},
		{"hazard costs health", 100, false, true, true, 85},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := board(snake("a", tc.health, Point{3, 3}, Point{3, 2}, Point{3, 1}))
			if tc.food {
				s.Food = []Point{{3, 4}}
			}
			if tc.hazard {
				s.Hazards = []Point{{3, 4}}
			}
			x := s.Step([]Move{Up}).Snakes[0]
			if x.Alive != tc.alive || max(0, x.Health) != tc.want {
				t.Fatalf("got %+v", x)
			}
		})
	}
}
func TestStarvedSnakeDoesNotCauseBodyCollision(t *testing.T) {
	s := board(snake("a", 100, Point{4, 4}, Point{4, 3}, Point{4, 2}), snake("b", 1, Point{5, 4}, Point{5, 5}, Point{5, 6}))
	n := s.Step([]Move{Right, Right})
	if !n.Snakes[0].Alive || n.Snakes[1].Alive {
		t.Fatalf("starved body must not collide: %+v", n.Snakes)
	}
}
func TestConstrictorRetainsOccupiedCells(t *testing.T) {
	s := board(snake("a", 100, Point{2, 2}, Point{2, 1}, Point{2, 0}, Point{2, 0}))
	s.Mode = "constrictor"
	n := s.Step([]Move{Right})
	x := n.Snakes[0]
	if !x.Alive || x.Health != 100 || len(x.Body) != 5 || x.Body[3] != (Point{2, 0}) || x.Body[4] != (Point{2, 0}) {
		t.Fatalf("wrong constrictor growth: %+v", x)
	}
}
func TestFromRequestValidation(t *testing.T) {
	s := board(snake("a", 100, Point{2, 2}, Point{2, 1}, Point{2, 0}))
	r := s.Request(0)
	if _, _, e := FromRequest(r); e != nil {
		t.Fatal(e)
	}
	r.You.ID = "missing"
	if _, _, e := FromRequest(r); e == nil {
		t.Fatal("must reject missing you")
	}
	r = s.Request(0)
	r.Board.Snakes[0].Body = nil
	if _, _, e := FromRequest(r); e == nil {
		t.Fatal("must reject empty body")
	}
}
