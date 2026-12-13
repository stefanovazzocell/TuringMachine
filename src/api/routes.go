package api

import (
	"net/http"
)

// Registers all the server routes
func (a *api) registerRoutes() {
	// GET /healthz
	a.mux.HandleFunc("GET /healthz", a.handleHealthz)
	// GET /api/game?difficulty=hard&choices=5
	// GET /api/game?id=XXXXX
	a.mux.HandleFunc("GET /api/game", a.handleGetGame)
	// POST /api/solve {criterias: [...], verifiers: [...]}
	a.mux.HandleFunc("POST /api/solve", a.handleSolveGame)
	// GET /api/verify?law=12&proposal=345
	a.mux.HandleFunc("GET /api/verify", a.handleVerify)

	// Default handler
	a.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
}

func (a *api) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
