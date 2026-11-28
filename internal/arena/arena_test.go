package arena

import (
	"reflect"
	"testing"

	"github.com/ifilippenkov/battlesnake-hillclimb/internal/bot"
)

func TestPairedSelfPlayAndReproducibility(t *testing.T) {
	c := bot.DefaultConfig()
	c.FixedNodes = true
	c.MaxNodes = 40
	c.MaxDepth = 2
	p := Policy{Kind: "search", Config: c}
	a := Run(p, []Policy{p}, 4, 12345, "standard", 150)
	b := Run(p, []Policy{p}, 4, 12345, "standard", 150)
	if a.Wins != a.Losses {
		t.Fatalf("paired identical bots must split wins: %+v", a)
	}
	if a.Wins != b.Wins || a.Draws != b.Draws || a.MeanTurns != b.MeanTurns || !reflect.DeepEqual(a.Deaths, b.Deaths) {
		t.Fatal("fixed-node arena should be reproducible")
	}
}
