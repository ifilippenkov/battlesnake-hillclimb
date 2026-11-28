// replaycheck compares policies from an actual saved /move request. Opponents
// use our frozen v0.1.0 policy; this is a counterfactual, not the recorded replay.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"runtime"

	"github.com/ifilippenkov/battlesnake-hillclimb/internal/arena"
	"github.com/ifilippenkov/battlesnake-hillclimb/internal/bot"
	"github.com/ifilippenkov/battlesnake-hillclimb/internal/game"
)

func probe(initial game.State, me int, policy arena.Policy, turns int) map[string]any {
	s := initial
	rng := rand.New(rand.NewSource(1))
	opponent := arena.Policy{Kind: "baseline", Config: policy.Config}
	var movesLog []string
	foods := 0
	firstFood := -1
	for n := 0; n < turns && s.Snakes[me].Alive && s.AliveCount() > 1; n++ {
		moves := make([]game.Move, len(s.Snakes))
		for i, x := range s.Snakes {
			if !x.Alive {
				continue
			}
			p := opponent
			if i == me {
				p = policy
			}
			moves[i] = p.Move(s, i, rng)
		}
		movesLog = append(movesLog, moves[me].String())
		next := s.Step(moves)
		if len(next.Snakes[me].Body) > len(s.Snakes[me].Body) {
			foods++
			if firstFood < 0 {
				firstFood = n + 1
			}
		}
		s = next
	}
	return map[string]any{"moves": movesLog, "food_eaten": foods, "first_food_after_moves": firstFood, "alive": s.Snakes[me].Alive, "health": s.Snakes[me].Health, "length": len(s.Snakes[me].Body), "death_cause": s.Snakes[me].Cause}
}

func main() {
	runtime.GOMAXPROCS(1)
	fixture := flag.String("fixture", "fixtures/replays/standard-food-turn-20.json", "saved real /move request")
	nodes := flag.Int("nodes", 1200, "equal fixed search nodes")
	turns := flag.Int("turns", 12, "short counterfactual horizon, no random food spawns")
	out := flag.String("out", "", "optional JSON report")
	flag.Parse()
	b, e := os.ReadFile(*fixture)
	if e != nil {
		panic(e)
	}
	var req game.Request
	if e = json.Unmarshal(b, &req); e != nil {
		panic(e)
	}
	s, me, e := game.FromRequest(req)
	if e != nil {
		panic(e)
	}
	c := bot.DefaultConfig()
	c.FixedNodes = true
	c.MaxNodes = *nodes
	c.MaxDepth = 5
	report := map[string]any{"fixture": *fixture, "original_turn": s.Turn, "fixed_nodes": *nodes, "horizon": *turns, "baseline": probe(s, me, arena.Policy{Kind: "baseline", Config: c}, *turns), "candidate": probe(s, me, arena.Policy{Kind: "search", Config: c}, *turns), "limitation": "Counterfactual from an actual position, with our frozen baseline controlling opponents. Not the original recorded opponent moves; random future food is not spawned."}
	b, e = json.MarshalIndent(report, "", "  ")
	if e != nil {
		panic(e)
	}
	fmt.Println(string(b))
	if *out != "" {
		if e = os.WriteFile(*out, append(b, '\n'), 0644); e != nil {
			panic(e)
		}
	}
}
