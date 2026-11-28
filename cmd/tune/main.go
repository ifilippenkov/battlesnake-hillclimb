package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/ifilippenkov/battlesnake-hillclimb/internal/arena"
	"github.com/ifilippenkov/battlesnake-hillclimb/internal/bot"
)

func save(path string, v any) {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		panic(e)
	}
	if e = os.WriteFile(path, append(b, '\n'), 0644); e != nil {
		panic(e)
	}
}
func mutate(w bot.Weights, r *rand.Rand) bot.Weights {
	fields := []*float64{&w.Territory, &w.Space, &w.Length, &w.Growth, &w.Food, &w.Health, &w.Trap, &w.Mobility, &w.Center}
	for n := 0; n < 1+r.Intn(2); n++ {
		p := fields[r.Intn(len(fields))]
		*p = math.Max(0.02, math.Min(500, *p*math.Exp(r.NormFloat64()*0.35)))
	}
	return w
}
func lowerBound(wins, losses int) float64 {
	n := float64(wins + losses)
	if n == 0 {
		return 0
	}
	p := float64(wins) / n
	z := 1.96
	return (p + z*z/(2*n) - z*math.Sqrt((p*(1-p)+z*z/(4*n))/n)) / (1 + z*z/n)
}
func main() {
	runtime.GOMAXPROCS(1)
	iterations := flag.Int("iterations", 20, "candidate mutations")
	games := flag.Int("games", 40, "paired training games per candidate")
	nodes := flag.Int("nodes", 600, "equal fixed search budget")
	seed := flag.Int64("seed", 40000, "training and mutation seed")
	mode := flag.String("mode", "standard", "game mode")
	initial := flag.String("weights", "configs/champion.json", "initial champion")
	out := flag.String("out", "results/tuning", "output directory")
	flag.Parse()
	if *iterations < 1 || *games < 12 || *games%2 != 0 || *nodes < 16 || (*mode != "standard" && *mode != "royale" && *mode != "constrictor") {
		panic("invalid tuning parameters")
	}
	if err := os.MkdirAll(*out, 0755); err != nil {
		panic(err)
	}
	champion, e := bot.LoadWeights(*initial)
	if e != nil {
		panic(e)
	}
	save(filepath.Join(*out, "initial.json"), champion)
	rng := rand.New(rand.NewSource(*seed))
	promotions := 0
	for i := 0; i < *iterations; i++ {
		start := time.Now()
		candidate := mutate(champion, rng)
		cfg := bot.DefaultConfig()
		cfg.FixedNodes = true
		cfg.MaxNodes = *nodes
		cfg.MaxDepth = 5
		cfg.Weights = candidate
		old := cfg
		old.Weights = champion
		// The champion and three distinct policies form the training gauntlet.
		opponents := []arena.Policy{{Kind: "search", Config: old}, {Kind: "greedy", Config: old}, {Kind: "food", Config: old}, {Kind: "space", Config: old}}
		training := arena.Run(arena.Policy{Kind: "search", Config: cfg}, opponents, *games, *seed, *mode, 350)
		control := arena.Run(arena.Policy{Kind: "search", Config: old}, opponents, *games, *seed, *mode, 350)
		promoted := false
		var holdout *arena.Summary
		if training.Points > control.Points {
			// Fresh unseen seeds for each candidate prevent repeated optimization
			// against the same validation set. Validation is directly vs champion.
			v := arena.Run(arena.Policy{Kind: "search", Config: cfg}, []arena.Policy{{Kind: "search", Config: old}}, *games, *seed+1000000+int64(i*10000), *mode, 350)
			holdout = &v
			if v.Wins+v.Losses >= 12 && lowerBound(v.Wins, v.Losses) > 0.5 {
				promoted = true
				champion = candidate
				promotions++
			}
		}
		report := map[string]any{"iteration": i + 1, "mode": *mode, "training_seed": *seed, "holdout_seed": *seed + 1000000 + int64(i*10000), "candidate": candidate, "training": training, "control": control, "holdout": holdout, "promoted": promoted, "wall_seconds": time.Since(start).Seconds(), "acceptance": "Higher paired training points AND 95% Wilson lower bound above .5 on decisive holdout games against the champion. Paired games are correlated; this bound is a conservative screening heuristic, not a formal independent-trial guarantee."}
		save(filepath.Join(*out, fmt.Sprintf("iteration-%03d.json", i+1)), report)
		save(filepath.Join(*out, "champion.json"), champion)
		fmt.Fprintf(os.Stderr, "iteration=%d candidate=%.1f control=%.1f promoted=%t elapsed=%.1fs\n", i+1, training.Points, control.Points, promoted, time.Since(start).Seconds())
	}
	save(filepath.Join(*out, "summary.json"), map[string]any{"iterations": *iterations, "promotions": promotions, "seed": *seed, "champion": champion})
}
