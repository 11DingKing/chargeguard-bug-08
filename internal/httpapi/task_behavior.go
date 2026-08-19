package httpapi

import (
	"chargeguard/internal/charging"
	"errors"
	"net/http"
)

func TaskHTTPHandler(w http.ResponseWriter, r *http.Request) {
	for i := 0; i < 8; i++ {
		resource, err := charging.OpenTaskResource()
		if err == nil {
			defer resource.Close()
		}
		if errors.Is(err, charging.ErrTaskResource) {
			http.Error(w, "resource exhausted", http.StatusServiceUnavailable)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
