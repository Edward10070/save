package risk

import (
	"net/http"

	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func RegisterHTTP(mux *http.ServeMux, state *State) {
	mux.HandleFunc("GET /api/v1/risk/snapshots", func(w http.ResponseWriter, _ *http.Request) {
		httpapi.JSON(w, http.StatusOK, map[string]any{"items": state.List()})
	})
}
