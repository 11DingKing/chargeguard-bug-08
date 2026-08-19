package httpapi

import (
	"chargeguard/internal/charging"
	"errors"
	"net/http"
)

func TaskHTTPHandler(w http.ResponseWriter, r *http.Request) {
	for i := 0; i < 8; i++ {
		err := charging.WithTaskResource(func() error { return nil })
		if errors.Is(err, charging.ErrTaskResource) {
			http.Error(w, "resource exhausted", http.StatusServiceUnavailable)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
