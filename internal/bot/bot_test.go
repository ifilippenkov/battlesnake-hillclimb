package bot

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/ifilippenkov/battlesnake-hillclimb/internal/baseline"
	"github.com/ifilippenkov/battlesnake-hillclimb/internal/game"
)

func TestReplayPursuesFoodBeforeHealthGetsLow(t *testing.T) {
	for _, name := range []string{"standard-food-turn-20.json", "standard-food-turn-40.json"} {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile("../../fixtures/replays/" + name)
			if e != nil {
				t.Fatal(e)
			}
			var request game.Request
			if e = json.Unmarshal(b, &request); e != nil {
				t.Fatal(e)
			}
			s, me, e := game.FromRequest(request)
			if e != nil {
				t.Fatal(e)
			}
			originalLength := len(s.Snakes[me].Body)
			c := DefaultConfig()
			c.FixedNodes = true
			c.MaxNodes = 1200
			c.MaxDepth = 5
			old := baseline.DefaultConfig()
			old.FixedNodes = true
			old.MaxNodes = 1200
			old.MaxDepth = 5
			for turn := 0; turn < 4 && len(s.Snakes[me].Body) == originalLength && s.Snakes[me].Alive; turn++ {
				moves := make([]game.Move, len(s.Snakes))
				for i, x := range s.Snakes {
					if !x.Alive {
						continue
					}
					if i == me {
						moves[i] = Choose(s, me, c).Move
					} else {
						moves[i] = baseline.Choose(s, i, old).Move
					}
				}
				s = s.Step(moves)
			}
			if !s.Snakes[me].Alive || len(s.Snakes[me].Body) <= originalLength {
				t.Fatalf("failed to eat safely from real high-health position: %+v", s.Snakes[me])
			}
		})
	}
}

func TestStillWantsSafeFoodWithLargeLengthLead(t *testing.T) {
	s := game.State{Width: 11, Height: 11, Mode: "standard", Food: []game.Point{{X: 4, Y: 6}, {X: 10, Y: 0}}, Snakes: []game.Snake{
		{ID: "me", Health: 100, Alive: true, Body: []game.Point{{X: 4, Y: 5}, {X: 4, Y: 4}, {X: 3, Y: 4}, {X: 3, Y: 3}, {X: 2, Y: 3}, {X: 2, Y: 2}, {X: 1, Y: 2}, {X: 1, Y: 1}, {X: 0, Y: 1}, {X: 0, Y: 0}}},
		{ID: "enemy", Health: 100, Alive: true, Body: []game.Point{{X: 9, Y: 9}, {X: 9, Y: 8}, {X: 9, Y: 7}}},
	}}
	c := fixed()
	c.MaxNodes = 1200
	if r := Choose(s, 0, c); r.Move != game.Up {
		t.Fatalf("ignored adjacent safe food despite a large length lead: %+v", r)
	}
}

func TestGrowthRewardDoesNotChangeConstrictor(t *testing.T) {
	s := tacticalBoard()
	s.Mode = "constrictor"
	a := fixed()
	b := a
	b.Weights.Growth = 0
	x, y := Choose(s, 0, a), Choose(s, 0, b)
	if x.Move != y.Move || x.Score != y.Score {
		t.Fatalf("automatic Constrictor growth must not receive food rewards: %+v %+v", x, y)
	}
}

func tacticalBoard() game.State {
	return game.State{Width: 11, Height: 11, Mode: "standard", Snakes: []game.Snake{
		{ID: "me", Health: 80, Alive: true, Body: []game.Point{{X: 4, Y: 5}, {X: 3, Y: 5}, {X: 2, Y: 5}}},
		{ID: "enemy", Health: 80, Alive: true, Body: []game.Point{{X: 6, Y: 5}, {X: 7, Y: 5}, {X: 8, Y: 5}}},
	}}
}
func fixed() Config {
	c := DefaultConfig()
	c.FixedNodes = true
	c.MaxNodes = 200
	c.MaxDepth = 3
	return c
}
func TestAvoidsEqualHeadFoodTrap(t *testing.T) {
	s := tacticalBoard()
	s.Food = []game.Point{{X: 5, Y: 5}}
	r := Choose(s, 0, fixed())
	if r.Move == game.Right {
		t.Fatal("must avoid possible equal head collision on food")
	}
}
func TestTakesOnlySurvivingMove(t *testing.T) {
	s := game.State{Width: 3, Height: 3, Mode: "standard", Snakes: []game.Snake{{ID: "me", Health: 1, Alive: true, Body: []game.Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0}}}}, Food: []game.Point{{X: 0, Y: 1}}}
	r := Choose(s, 0, fixed())
	if r.Move != game.Up {
		t.Fatalf("only up survives: %+v", r)
	}
}
func TestFixedSearchIsDeterministic(t *testing.T) {
	s := tacticalBoard()
	a := Choose(s, 0, fixed())
	for i := 0; i < 5; i++ {
		b := Choose(s, 0, fixed())
		if a.Move != b.Move || a.Score != b.Score || a.Nodes != b.Nodes {
			t.Fatalf("not reproducible: %+v %+v", a, b)
		}
	}
}
func TestBudgetReturnsCompletedDecision(t *testing.T) {
	c := DefaultConfig()
	c.Budget = time.Millisecond
	c.MaxNodes = 500000
	r := Choose(tacticalBoard(), 0, c)
	if r.Depth < 1 || r.Move > game.Right {
		t.Fatalf("missing fallback %+v", r)
	}
}
func BenchmarkChooseDuels(b *testing.B) {
	s := tacticalBoard()
	c := fixed()
	c.MaxNodes = 2000
	c.MaxDepth = 6
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Choose(s, 0, c)
	}
}
