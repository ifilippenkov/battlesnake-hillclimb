// This test-only module links the official AGPL-3.0 rules as an independent
// oracle. Neither the production server nor the local trainer imports it.
package oracle

import (
	"math/rand"
	"reflect"
	"testing"

	rules "github.com/BattlesnakeOfficial/rules"
	"github.com/ifilippenkov/battlesnake-hillclimb/internal/arena"
	"github.com/ifilippenkov/battlesnake-hillclimb/internal/game"
)

func reference(s game.State, moves []game.Move) *rules.BoardState {
	b := rules.NewBoardState(s.Width, s.Height)
	b.Turn = s.Turn
	for _, p := range s.Food {
		b.Food = append(b.Food, rules.Point{X: p.X, Y: p.Y})
	}
	for _, p := range s.Hazards {
		b.Hazards = append(b.Hazards, rules.Point{X: p.X, Y: p.Y})
	}
	var ms []rules.SnakeMove
	for i, x := range s.Snakes {
		if !x.Alive {
			continue
		}
		xs := rules.Snake{ID: x.ID, Health: x.Health}
		for _, p := range x.Body {
			xs.Body = append(xs.Body, rules.Point{X: p.X, Y: p.Y})
		}
		b.Snakes = append(b.Snakes, xs)
		ms = append(ms, rules.SnakeMove{ID: x.ID, Move: moves[i].String()})
	}
	settings := rules.NewSettingsWithParams(rules.ParamHazardDamagePerTurn, "14")
	stages := []func(*rules.BoardState, rules.Settings, []rules.SnakeMove) (bool, error){rules.MoveSnakesStandard, rules.ReduceSnakeHealthStandard, rules.DamageHazardsStandard, rules.FeedSnakesStandard, rules.EliminateSnakesStandard}
	if s.Mode == "constrictor" {
		stages = append(stages, rules.RemoveFoodConstrictor, rules.GrowSnakesConstrictor)
	}
	for _, f := range stages {
		if _, e := f(b, settings, ms); e != nil {
			panic(e)
		}
	}
	return b
}

func TestDifferentialOfficialRules(t *testing.T) {
	checks := 0
	for _, mode := range []string{"standard", "royale", "constrictor"} {
		for seed := int64(0); seed < 30; seed++ {
			s := arena.NewState(seed, mode, 2)
			rng := rand.New(rand.NewSource(seed + 100))
			for turn := 0; turn < 60 && s.AliveCount() == 2; turn++ {
				if mode == "royale" {
					s.Hazards = []game.Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0}, {X: 0, Y: 1}, {X: 0, Y: 2}}
				}
				for _, a := range game.Moves {
					for _, b := range game.Moves {
						moves := []game.Move{a, b}
						ours := s.Step(moves)
						official := reference(s, moves)
						for i, x := range official.Snakes {
							y := ours.Snakes[i]
							live := x.EliminatedCause == rules.NotEliminated
							if y.Alive != live {
								t.Fatalf("mode=%s seed=%d turn=%d moves=%v official=%+v ours=%+v", mode, seed, turn, moves, x, y)
							}
							if live {
								var body []game.Point
								for _, p := range x.Body {
									body = append(body, game.Point{X: p.X, Y: p.Y})
								}
								if x.Health != y.Health || !reflect.DeepEqual(body, y.Body) {
									t.Fatalf("survivor mismatch: official=%+v ours=%+v", x, y)
								}
							}
						}
						checks++
					}
				}
				moves := make([]game.Move, 2)
				for i := range s.Snakes {
					options := s.LegalMoves(i)
					if len(options) > 0 {
						moves[i] = options[rng.Intn(len(options))]
					}
				}
				s = s.Step(moves)
			}
		}
	}
	t.Logf("compared %d simultaneous turns against BattlesnakeOfficial/rules v1.2.3", checks)
}
