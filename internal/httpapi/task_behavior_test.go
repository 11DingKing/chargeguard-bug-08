package httpapi

import (
	"chargeguard/internal/charging"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTaskBehavior(t *testing.T) {
	charging.ResetTaskResources()
	rr := httptest.NewRecorder()
	TaskHTTPHandler(rr, httptest.NewRequest("POST", "/task", nil))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
}
