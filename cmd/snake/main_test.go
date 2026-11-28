package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ifilippenkov/battlesnake-hillclimb/internal/bot"
)

const moveJSON = `{"game":{"id":"test","timeout":500,"ruleset":{"name":"standard"}},"turn":0,"board":{"width":11,"height":11,"food":[{"x":1,"y":2}],"hazards":[],"snakes":[{"id":"me","health":100,"body":[{"x":1,"y":1},{"x":1,"y":1},{"x":1,"y":1}]}]},"you":{"id":"me"}}`

func TestAPI(t *testing.T) {
	s := service{cfg: bot.DefaultConfig(), busy: make(chan struct{}, 1)}
	handler := s.handler()
	for _, path := range []string{"/", "/health"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
	}
	for _, path := range []string{"/start", "/end", "/move"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader(moveJSON)))
		if w.Code != 200 {
			t.Fatal(path, w.Code, w.Body.String())
		}
		if path == "/move" {
			var v map[string]string
			if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil || v["move"] == "" {
				t.Fatal("invalid move response")
			}
		}
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/move", strings.NewReader(`{}`)))
	if w.Code != 400 {
		t.Fatal("invalid board must be rejected")
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/move", strings.NewReader(moveJSON+` {}`)))
	if w.Code != 400 {
		t.Fatal("trailing JSON must be rejected")
	}
}
func TestBusyServerUsesEmergencyPolicy(t *testing.T) {
	s := service{cfg: bot.DefaultConfig(), busy: make(chan struct{}, 1)}
	s.busy <- struct{}{}
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, httptest.NewRequest("POST", "/move", strings.NewReader(moveJSON)))
	if w.Code != 200 || s.fallbacks.Load() != 1 {
		t.Fatal("busy request must still get a move")
	}
}
