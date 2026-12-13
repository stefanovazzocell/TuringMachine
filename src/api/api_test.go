package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanovazzocell/TuringMachine/src/api"
	"github.com/stefanovazzocell/TuringMachine/src/turingmachine/game"
)

func newTestHandler(t *testing.T) (http.Handler, game.Game) {
	t.Helper()

	ctx := context.Background()
	g4, err := game.RandomSolvableGame(ctx, 4, game.HardDifficulty)
	if err != nil {
		t.Fatalf("failed to generate 4-choice game: %v", err)
	}
	g5, err := game.RandomSolvableGame(ctx, 5, game.HardDifficulty)
	if err != nil {
		t.Fatalf("failed to generate 5-choice game: %v", err)
	}
	g6, err := game.RandomSolvableGame(ctx, 6, game.HardDifficulty)
	if err != nil {
		t.Fatalf("failed to generate 6-choice game: %v", err)
	}

	raw := make([]byte, 3*game.MaxNumberOfChoicesPerGame)
	g4.WriteTo(raw, 0)
	g5.WriteTo(raw, game.MaxNumberOfChoicesPerGame)
	g6.WriteTo(raw, 2*game.MaxNumberOfChoicesPerGame)

	dbPath := filepath.Join(t.TempDir(), "games")
	if err := os.WriteFile(dbPath, raw, 0o600); err != nil {
		t.Fatalf("failed to write temp store: %v", err)
	}

	srv := &http.Server{}
	a, err := api.NewApi(srv, api.NewAPIConfig(dbPath, "https://example.com"))
	if err != nil {
		t.Fatalf("NewApi failed: %v", err)
	}
	t.Cleanup(a.Close)

	return srv.Handler, g4
}

func assertJSONHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}
	if nosniff := rec.Header().Get("X-Content-Type-Options"); nosniff != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want %q", nosniff, "nosniff")
	}
}

func TestHealthz(t *testing.T) {
	t.Parallel()
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want %d", rec.Code, http.StatusOK)
	}
	assertJSONHeaders(t, rec)

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode /healthz response: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %q, want %q", body["status"], "ok")
	}
}

func TestCORSPreflight(t *testing.T) {
	t.Parallel()
	h, _ := newTestHandler(t)

	for _, path := range []string{"/api/game", "/api/solve", "/api/verify", "/healthz"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, path, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusNoContent {
				t.Fatalf("OPTIONS %s status = %d, want %d", path, rec.Code, http.StatusNoContent)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://example.com" {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "https://example.com")
			}
			if got := rec.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, "GET") || !strings.Contains(got, "POST") || !strings.Contains(got, "OPTIONS") {
				t.Errorf("Access-Control-Allow-Methods = %q, want GET, POST, OPTIONS", got)
			}
			if got := rec.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type" {
				t.Errorf("Access-Control-Allow-Headers = %q, want %q", got, "Content-Type")
			}
			if got := rec.Header().Get("Access-Control-Max-Age"); got != api.CorsMaxAge {
				t.Errorf("Access-Control-Max-Age = %q, want %q", got, api.CorsMaxAge)
			}
		})
	}
}

func TestGetGame(t *testing.T) {
	t.Parallel()
	h, g4 := newTestHandler(t)

	t.Run("InvalidChoices", func(t *testing.T) {
		for _, q := range []string{
			"choices=0",
			"choices=1",
			"choices=2",
			"choices=3",
			"choices=2&difficulty=easy",
			"choices=3&difficulty=hard",
			"choices=7",
			"choices=abc",
			"criterias=2",
			"criterias=3",
		} {
			req := httptest.NewRequest(http.MethodGet, "/api/game?"+q, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("GET /api/game?%s status = %d, want %d", q, rec.Code, http.StatusBadRequest)
			}
		}
	})

	t.Run("ValidRandomWithDifficulty", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/game?choices=4&difficulty=easy", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		assertJSONHeaders(t, rec)

		var resp api.GameResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode GameResponse: %v", err)
		}
		if len(resp.Criterias) != 4 || len(resp.Verifiers) != 4 || len(resp.Laws) != 4 {
			t.Errorf("unexpected card counts: %+v", resp)
		}
	})

	t.Run("ValidById", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/game?id="+g4.String(), nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		assertJSONHeaders(t, rec)

		var resp api.GameResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode GameResponse: %v", err)
		}
		if resp.Id != g4.String() {
			t.Errorf("Id = %q, want %q", resp.Id, g4.String())
		}
	})
}

func TestSolveGame(t *testing.T) {
	t.Parallel()
	h, _ := newTestHandler(t)

	t.Run("Valid", func(t *testing.T) {
		body := `{"criterias":[4,9,11,14],"verifiers":[447,646,566,322]}`
		req := httptest.NewRequest(http.MethodPost, "/api/solve", strings.NewReader(body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		assertJSONHeaders(t, rec)

		var resp api.SolverResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode SolverResponse: %v", err)
		}
		if len(resp.Solutions) != 1 {
			t.Errorf("expected 1 solution, got %v", resp.Solutions)
		}
	})

	t.Run("UnknownCriteriaNoPanic", func(t *testing.T) {
		for _, body := range []string{
			`{"criterias":[0],"verifiers":[447]}`,
			`{"criterias":[99],"verifiers":[447]}`,
			`{"criterias":[255],"verifiers":[447]}`,
		} {
			req := httptest.NewRequest(http.MethodPost, "/api/solve", strings.NewReader(body))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Errorf("POST /api/solve %s status = %d, want %d", body, rec.Code, http.StatusNotFound)
			}
		}
	})

	t.Run("NegativeValues", func(t *testing.T) {
		for _, body := range []string{
			`{"criterias":[-1],"verifiers":[447]}`,
			`{"criterias":[4],"verifiers":[-1]}`,
			`{"criterias":[-100],"verifiers":[-100]}`,
		} {
			req := httptest.NewRequest(http.MethodPost, "/api/solve", strings.NewReader(body))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("POST /api/solve %s status = %d, want %d", body, rec.Code, http.StatusBadRequest)
			}
		}
	})

	t.Run("OversizedBody", func(t *testing.T) {
		padding := bytes.Repeat([]byte(" "), 5000)
		body := append(padding, []byte(`{"criterias":[4],"verifiers":[447]}`)...)
		req := httptest.NewRequest(http.MethodPost, "/api/solve", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("oversized body status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
		}
	})
}

func TestVerifyCode335(t *testing.T) {
	t.Parallel()
	h, _ := newTestHandler(t)

	// Law 1: △ = 1 (false for 335)
	// Law 16: △ > 1 (true for 335)
	cases := []struct {
		query    string
		expected bool
	}{
		{"law=1&proposal=335", false},
		{"law=16&proposal=335", true},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/api/verify?"+tc.query, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/verify?%s status = %d, want %d", tc.query, rec.Code, http.StatusOK)
		}
		assertJSONHeaders(t, rec)

		var resp api.VerifyResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode VerifyResponse: %v", err)
		}
		if resp.Check != tc.expected {
			t.Errorf("GET /api/verify?%s check = %v, want %v", tc.query, resp.Check, tc.expected)
		}
	}
}
