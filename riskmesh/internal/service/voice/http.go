package voice

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func RegisterHTTP(mux *http.ServeMux, service *Service) {
	mux.HandleFunc("POST /api/v1/outbound/calls", func(w http.ResponseWriter, r *http.Request) {
		var request CallRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			httpapi.JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
			return
		}
		call, err := service.Create(r.Context(), request)
		if err != nil {
			httpapi.JSONError(w, mapCallError(err), "call_create_failed", err.Error())
			return
		}
		httpapi.JSON(w, http.StatusAccepted, call)
	})
	mux.HandleFunc("GET /api/v1/outbound/calls/{callId}", func(w http.ResponseWriter, r *http.Request) {
		call, err := service.Get(r.Context(), r.PathValue("callId"))
		if err != nil {
			httpapi.JSONError(w, mapCallError(err), "call_get_failed", err.Error())
			return
		}
		httpapi.JSON(w, http.StatusOK, call)
	})
	mux.HandleFunc("POST /api/v1/outbound/calls/{callId}/cancel", func(w http.ResponseWriter, r *http.Request) {
		call, err := service.Cancel(r.Context(), r.PathValue("callId"))
		if err != nil {
			httpapi.JSONError(w, mapCallError(err), "call_cancel_failed", err.Error())
			return
		}
		httpapi.JSON(w, http.StatusOK, call)
	})
}

func mapCallError(err error) int {
	switch {
	case errors.Is(err, ErrCallNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrInvalidCall):
		return http.StatusBadRequest
	case errors.Is(err, ErrCallDuplicate):
		return http.StatusConflict
	default:
		return http.StatusBadGateway
	}
}
