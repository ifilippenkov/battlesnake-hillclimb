package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/ifilippenkov/battlesnake-hillclimb/internal/bot"
	"github.com/ifilippenkov/battlesnake-hillclimb/internal/game"
)

var version = "0.2.0"

type service struct {
	cfg       bot.Config
	busy      chan struct{}
	requests  atomic.Uint64
	fallbacks atomic.Uint64
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func (s *service) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != "GET" {
			w.WriteHeader(405)
			return
		}
		reply(w, 200, map[string]string{"apiversion": "1", "author": "ifilippenkov", "color": "#2563eb", "head": "default", "tail": "default", "version": version})
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"status": "ok", "version": version, "moves": s.requests.Load(), "fallbacks": s.fallbacks.Load(), "cpu_threads": runtime.GOMAXPROCS(0)})
	})
	for _, path := range []string{"/start", "/end"} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" {
				w.WriteHeader(405)
				return
			}
			_, _ = io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, 2<<20))
			reply(w, 200, map[string]any{})
		})
	}
	mux.HandleFunc("/move", s.move)
	return mux
}
func (s *service) move(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	if r.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	var req game.Request
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
	if err := decoder.Decode(&req); err != nil {
		reply(w, 400, map[string]string{"error": "invalid JSON"})
		return
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		reply(w, 400, map[string]string{"error": "expected one JSON object"})
		return
	}
	state, me, err := game.FromRequest(req)
	if err != nil {
		reply(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.requests.Add(1)
	cfg := s.cfg
	allowed := req.Game.Timeout
	if allowed <= 0 {
		allowed = 500
	}
	remaining := time.Duration(allowed)*time.Millisecond - time.Since(start) - 100*time.Millisecond
	if remaining < cfg.Budget {
		cfg.Budget = remaining
	}
	var result bot.Result
	select {
	case s.busy <- struct{}{}:
		func() {
			defer func() { <-s.busy }()
			if cfg.Budget < time.Millisecond {
				result.Move = bot.Greedy(state, me, cfg.Weights)
				s.fallbacks.Add(1)
				return
			}
			if state.AliveCount() > 2 {
				cfg.MaxDepth = min(cfg.MaxDepth, 4)
				cfg.MaxNodes = min(cfg.MaxNodes, 2500)
			}
			result = bot.Choose(state, me, cfg)
		}()
	default:
		// Give concurrent games a small tactical search as well: repeatedly
		// arriving behind another game must not reduce them to one-ply forever.
		if cfg.Budget < time.Millisecond {
			result.Move = bot.Greedy(state, me, cfg.Weights)
		} else {
			cfg.Budget = min(cfg.Budget, 3*time.Millisecond)
			cfg.MaxNodes = min(cfg.MaxNodes, 400)
			cfg.MaxDepth = min(cfg.MaxDepth, 3)
			result = bot.Choose(state, me, cfg)
		}
		s.fallbacks.Add(1)
	}
	reply(w, 200, map[string]string{"move": result.Move.String()})
	if os.Getenv("LOG_MOVES") == "1" {
		slog.Info("move", "game", req.Game.ID, "turn", req.Turn, "move", result.Move.String(), "depth", result.Depth, "nodes", result.Nodes, "elapsed_ms", float64(time.Since(start).Microseconds())/1000)
	}
}
func number(name string, def, low, high int) int {
	v := os.Getenv(name)
	if v == "" {
		return def
	}
	n, e := strconv.Atoi(v)
	if e != nil || n < low || n > high {
		slog.Error("invalid setting", "name", name, "min", low, "max", high)
		os.Exit(1)
	}
	return n
}
func main() {
	runtime.GOMAXPROCS(1)
	weights, e := bot.LoadWeights(os.Getenv("WEIGHTS_FILE"))
	if e != nil {
		slog.Error("load weights", "error", e)
		os.Exit(1)
	}
	cfg := bot.DefaultConfig()
	cfg.Weights = weights
	cfg.Budget = time.Duration(number("MOVE_BUDGET_MS", 45, 1, 200)) * time.Millisecond
	cfg.MaxNodes = number("MAX_NODES", 18000, 16, 500000)
	cfg.MaxDepth = number("MAX_DEPTH", 8, 1, 12)
	s := service{cfg: cfg, busy: make(chan struct{}, 1)}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := http.Server{Addr: net.JoinHostPort(os.Getenv("HOST"), port), Handler: s.handler(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 2 * time.Second, IdleTimeout: 30 * time.Second}
	slog.Info("Cobalt Coil ready", "address", server.Addr, "version", version, "budget_ms", cfg.Budget.Milliseconds(), "cpu_threads", runtime.GOMAXPROCS(0))
	if err := server.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
