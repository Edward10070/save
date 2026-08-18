package market

import (
	"encoding/json"
	"net/http"

	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func RegisterHTTP(mux *http.ServeMux, service *Service) {
	mux.HandleFunc("POST /api/v1/market/events", func(w http.ResponseWriter, r *http.Request) {
		var input PublishInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			httpapi.JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
			return
		}
		event, err := service.Publish(r.Context(), input)
		if err != nil {
			httpapi.JSONError(w, http.StatusBadGateway, "publish_failed", err.Error())
			return
		}
		httpapi.JSON(w, http.StatusAccepted, event)
	})
}
