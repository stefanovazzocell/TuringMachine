package api

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"

	"github.com/stefanovazzocell/TuringMachine/src/turingmachine/game"
)

const maxSolverBodyBytes = 4096

type SolverResponse struct {
	Id        string   `json:"id"`
	Solutions []string `json:"solutions"`
	Criterias []int    `json:"criterias"`
	Verifiers []string `json:"verifiers"`
	Laws      []int    `json:"laws"`
}

// Writes a SolverResponse into a responsewriter
func writeSolverResponse(w http.ResponseWriter, g game.Game) {
	codes := g.GetMask().GetAllCodes()
	codesStr := make([]string, len(codes))
	for i := range len(codes) {
		codesStr[i] = codes[i].String()
	}

	criteriaCards, verificationCards, laws := g.GetCards()

	writeJSON(w, http.StatusOK, SolverResponse{
		Id:        g.String(),
		Solutions: codesStr,
		Criterias: criteriaCards,
		Verifiers: verificationCards,
		Laws:      laws,
	})
}

type SolverRequest struct {
	Criterias []int `json:"criterias"`
	Verifiers []int `json:"verifiers"`
}

func (sr SolverRequest) GetCriteriasVerifiers() (criterias []uint8, verifiers []uint16, ok bool) {
	// Request validation
	n := len(sr.Criterias)
	if n <= 0 || n > game.MaxNumberOfChoicesPerGame || n != len(sr.Verifiers) {
		return
	}
	criterias = make([]uint8, n)
	verifiers = make([]uint16, n)
	for i := range n {
		c := sr.Criterias[i]
		v := sr.Verifiers[i]
		if c < 0 || c > math.MaxUint8 || v < 0 || v > math.MaxUint16 {
			return nil, nil, false
		}
		criterias[i] = uint8(c)
		verifiers[i] = uint16(v)
	}
	ok = true
	return
}

// Handles POST /api/solve {criterias: [...], verifiers: [...]}
func (a *api) handleSolveGame(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxSolverBodyBytes)
	request := SolverRequest{}
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	criterias, verifiers, ok := request.GetCriteriasVerifiers()
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	g, ok := game.GameFromCards(criterias, verifiers)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	writeSolverResponse(w, g)
}
