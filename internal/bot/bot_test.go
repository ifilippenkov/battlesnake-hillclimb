package bot

import (
	"testing"
	"time"

	"github.com/ifilippenkov/battlesnake-hillclimb/internal/game"
)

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
