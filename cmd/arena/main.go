package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/ifilippenkov/battlesnake-hillclimb/internal/arena"
	"github.com/ifilippenkov/battlesnake-hillclimb/internal/bot"
)

func main() {
	runtime.GOMAXPROCS(1)
	games := flag.Int("games", 100, "even number of games, paired starts")
	seed := flag.Int64("seed", 1000, "first seed")
	mode := flag.String("mode", "standard", "standard, royale or constrictor")
	opponentNames := flag.String("opponents", "greedy,food,space,random", "comma-separated policies: baseline, search, greedy, food, space, random")
	weights := flag.String("weights", "", "candidate weights JSON")
	otherWeights := flag.String("opponent-weights", "", "opponent weights JSON")
	policy := flag.String("policy", "search", "candidate policy")
	nodes := flag.Int("nodes", 1200, "fixed search nodes per move")
	depth := flag.Int("depth", 5, "maximum search depth")
	maxTurns := flag.Int("max-turns", 500, "turn cap; surviving games count as draws")
	out := flag.String("out", "", "optional report path")
	flag.Parse()
	if *games < 2 || *games%2 != 0 || *nodes < 16 || *depth < 1 || *maxTurns < 1 || (*mode != "standard" && *mode != "royale" && *mode != "constrictor") || !arena.ValidPolicy(*policy) {
		fmt.Fprintln(os.Stderr, "invalid options (games must be positive and even)")
		os.Exit(2)
	}
	cfg := bot.DefaultConfig()
	cfg.MaxNodes = *nodes
	cfg.MaxDepth = *depth
	cfg.FixedNodes = true
	w, e := bot.LoadWeights(*weights)
	if e != nil {
		panic(e)
	}
	cfg.Weights = w
	other := cfg
	other.Weights, e = bot.LoadWeights(*otherWeights)
	if e != nil {
		panic(e)
	}
	var opponents []arena.Policy
	for _, name := range strings.Split(*opponentNames, ",") {
		if !arena.ValidPolicy(name) {
			panic("invalid opponent: " + name)
		}
		opponents = append(opponents, arena.Policy{Kind: name, Config: other})
	}
	start := time.Now()
	result := arena.Run(arena.Policy{Kind: *policy, Config: cfg}, opponents, *games, *seed, *mode, *maxTurns)
	report := map[string]any{"kind": "local_training_arena", "mode": *mode, "seed": *seed, "paired_starts": true, "fixed_nodes": *nodes, "max_depth": *depth, "max_turns": *maxTurns, "candidate_policy": *policy, "candidate_weights": w, "opponents": *opponentNames, "opponent_weights": other.Weights, "wall_seconds": time.Since(start).Seconds(), "result": result, "limitation": "Original local policies, not course reference snakes; random food differs from the hosted arena."}
	b, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(b))
	if *out != "" {
		if e = os.WriteFile(*out, append(b, '\n'), 0644); e != nil {
			panic(e)
		}
	}
}
