// Package arena supplies deterministic, paired local experiments. Its random
// board generation is a training environment, not a claim to reproduce arena RNG.
package arena

import (
	"fmt"
	"math/rand"
	"sort"
	"time"

	"github.com/ifilippenkov/battlesnake-hillclimb/internal/baseline"
	"github.com/ifilippenkov/battlesnake-hillclimb/internal/bot"
	"github.com/ifilippenkov/battlesnake-hillclimb/internal/game"
)

type Policy struct {
	Kind   string
	Config bot.Config
}

func (p Policy) Move(s game.State, me int, rng *rand.Rand) game.Move {
	switch p.Kind {
	case "baseline":
		c := baseline.DefaultConfig()
		c.Budget, c.MaxNodes, c.MaxDepth, c.FixedNodes = p.Config.Budget, p.Config.MaxNodes, p.Config.MaxDepth, p.Config.FixedNodes
		w := p.Config.Weights
		c.Weights = baseline.Weights{Territory: w.Territory, Space: w.Space, Length: w.Length, Food: w.Food, Health: w.Health, Trap: w.Trap, Mobility: w.Mobility, Center: w.Center}
		return baseline.Choose(s, me, c).Move
	case "search":
		return bot.Choose(s, me, p.Config).Move
	case "greedy":
		return bot.Greedy(s, me, p.Config.Weights)
	case "food", "space", "random":
		moves := s.LegalMoves(me)
		if len(moves) == 0 {
			return game.Up
		}
		if p.Kind == "random" {
			return moves[rng.Intn(len(moves))]
		}
		w := p.Config.Weights
		if p.Kind == "food" {
			w.Food *= 5
			w.Length *= 2
			w.Territory = 0
			w.Space = 0.2
			w.Trap *= 0.2
		} else {
			w.Space *= 3
			w.Trap *= 3
			w.Food = 1
			w.Territory *= 2
		}
		return bot.Greedy(s, me, w)
	default:
		panic("unknown policy: " + p.Kind)
	}
}
func ValidPolicy(s string) bool {
	return s == "search" || s == "baseline" || s == "greedy" || s == "food" || s == "space" || s == "random"
}

type Summary struct {
	Games           int            `json:"games"`
	Wins            int            `json:"wins"`
	Losses          int            `json:"losses"`
	Draws           int            `json:"draws"`
	Points          float64        `json:"points"`
	WinRate         float64        `json:"win_rate"`
	ScoreRate       float64        `json:"score_rate"`
	MeanTurns       float64        `json:"mean_turns"`
	FoodEaten       int            `json:"candidate_food_eaten"`
	FoodPerGame     float64        `json:"candidate_food_per_game"`
	OpponentFood    int            `json:"opponent_food_eaten"`
	MeanFinalLength float64        `json:"candidate_mean_final_length"`
	P50MS           float64        `json:"move_p50_ms"`
	P95MS           float64        `json:"move_p95_ms"`
	MaxMS           float64        `json:"move_max_ms"`
	Deaths          map[string]int `json:"candidate_deaths"`
}

func NewState(seed int64, mode string, count int) game.State {
	rng := rand.New(rand.NewSource(seed))
	s := game.State{Width: 11, Height: 11, Mode: mode, HazardDamage: 14, ShrinkEvery: 25}
	starts := []game.Point{{X: 1, Y: 1}, {X: 9, Y: 9}, {X: 1, Y: 9}, {X: 9, Y: 1}}
	// Alternate diagonals without introducing unequal distances to edges.
	if rng.Intn(2) == 1 {
		starts[0], starts[2] = starts[2], starts[0]
		starts[1], starts[3] = starts[3], starts[1]
	}
	for i := 0; i < count; i++ {
		p := starts[i]
		s.Snakes = append(s.Snakes, game.Snake{ID: fmt.Sprintf("snake-%d", i), Health: 100, Alive: true, Body: []game.Point{p, p, p}})
	}
	if mode != "constrictor" {
		s.Food = append(s.Food, game.Point{X: 5, Y: 5})
		for len(s.Food) < 5 {
			addFood(&s, rng)
		}
	}
	return s
}
func addFood(s *game.State, rng *rand.Rand) {
	var empty []game.Point
	for y := 0; y < s.Height; y++ {
		for x := 0; x < s.Width; x++ {
			p := game.Point{X: x, Y: y}
			if game.Contains(s.Food, p) {
				continue
			}
			used := false
			for _, snake := range s.Snakes {
				if snake.Alive && game.Contains(snake.Body, p) {
					used = true
					break
				}
			}
			if !used {
				empty = append(empty, p)
			}
		}
	}
	if len(empty) > 0 {
		s.Food = append(s.Food, empty[rng.Intn(len(empty))])
	}
}
func environment(s *game.State, foodRNG, hazardRNG *rand.Rand, bounds *[4]int) {
	if s.Mode != "constrictor" {
		if len(s.Food) < 1 {
			addFood(s, foodRNG)
		}
		if foodRNG.Intn(100) < 15 {
			addFood(s, foodRNG)
		}
	}
	if s.Mode == "royale" && s.Turn%25 == 0 {
		side := hazardRNG.Intn(4)
		switch side {
		case 0:
			bounds[0]++
		case 1:
			bounds[1]--
		case 2:
			bounds[2]++
		case 3:
			bounds[3]--
		}
		s.Hazards = nil
		for y := 0; y < s.Height; y++ {
			for x := 0; x < s.Width; x++ {
				if x < bounds[0] || x > bounds[1] || y < bounds[2] || y > bounds[3] {
					s.Hazards = append(s.Hazards, game.Point{X: x, Y: y})
				}
			}
		}
	}
}

// Run uses games in pairs: identical seed, candidate at each starting position.
// Random food draws diverge when policies create different occupied cells.
func Run(candidate Policy, opponents []Policy, games int, seed int64, mode string, maxTurns int) Summary {
	result := Summary{Deaths: map[string]int{}}
	var latencies []float64
	totalTurns := 0
	totalLength := 0
	for n := 0; n < games; n++ {
		pair := n / 2
		candidateIndex := n % 2
		s := NewState(seed+int64(pair), mode, 2)
		foodRNG := rand.New(rand.NewSource(seed + int64(pair) + 1000003))
		hazardRNG := rand.New(rand.NewSource(seed + int64(pair) + 2000003))
		policyRNG := [2]*rand.Rand{rand.New(rand.NewSource(seed + int64(pair) + 3000003)), rand.New(rand.NewSource(seed + int64(pair) + 4000003))}
		bounds := [4]int{0, 10, 0, 10}
		opponent := opponents[pair%len(opponents)]
		for s.AliveCount() > 1 && s.Turn < maxTurns {
			moves := make([]game.Move, 2)
			for i := range s.Snakes {
				p := opponent
				if i == candidateIndex {
					p = candidate
				}
				start := time.Now()
				moves[i] = p.Move(s, i, policyRNG[i])
				if i == candidateIndex {
					latencies = append(latencies, float64(time.Since(start).Microseconds())/1000)
				}
			}
			next := s.Step(moves)
			if mode != "constrictor" {
				for i := range s.Snakes {
					if s.Snakes[i].Alive && len(next.Snakes[i].Body) > len(s.Snakes[i].Body) {
						if i == candidateIndex {
							result.FoodEaten++
						} else {
							result.OpponentFood++
						}
					}
				}
			}
			s = next
			environment(&s, foodRNG, hazardRNG, &bounds)
		}
		result.Games++
		totalTurns += s.Turn
		totalLength += len(s.Snakes[candidateIndex].Body)
		alive := s.AliveCount()
		if alive == 1 && s.Snakes[candidateIndex].Alive {
			result.Wins++
			result.Points++
		} else if alive == 1 {
			result.Losses++
		} else {
			result.Draws++
			result.Points += 0.5
		}
		if !s.Snakes[candidateIndex].Alive {
			result.Deaths[s.Snakes[candidateIndex].Cause]++
		}
	}
	if result.Games > 0 {
		result.WinRate = float64(result.Wins) / float64(result.Games)
		result.ScoreRate = result.Points / float64(result.Games)
		result.MeanTurns = float64(totalTurns) / float64(result.Games)
		result.FoodPerGame = float64(result.FoodEaten) / float64(result.Games)
		result.MeanFinalLength = float64(totalLength) / float64(result.Games)
	}
	if len(latencies) > 0 {
		sort.Float64s(latencies)
		result.P50MS = latencies[len(latencies)/2]
		result.P95MS = latencies[min(len(latencies)-1, len(latencies)*95/100)]
		result.MaxMS = latencies[len(latencies)-1]
	}
	return result
}
