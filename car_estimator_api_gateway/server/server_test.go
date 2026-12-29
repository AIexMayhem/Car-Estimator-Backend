package server

import (
	"github.com/nikita-itmo-gh-acc/car_estimator_api_gateway/config"
	"github.com/nikita-itmo-gh-acc/car_estimator_api_gateway/utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGatewayBoundaries(t *testing.T) {
	s, err := NewServer(&config.Config{ProfileServiceAddr: "127.0.0.1:1", FeedServiceAddr: "127.0.0.1:1", PredictionServiceAddr: "127.0.0.1:1"}, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	for _, tc := range []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/livez", "", 200}, {"GET", "/readyz", "", 503}, {"POST", "/prediction", "{}", 400},
		{"GET", "/feed/listings?page_size=500", "", 400}, {"GET", "/feed/listings?page_number=x", "", 400},
		{"POST", "/profile/login", strings.Repeat("x", 1048577), 413}, {"POST", "/feed/listings", "{}{}", 400},
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if w.Code != tc.want {
			t.Errorf("%s got %d", tc.path, w.Code)
		}
	}
}
func TestSafeErrors(t *testing.T) {
	for c, want := range map[codes.Code]int{codes.Unknown: 500, codes.Unavailable: 503, codes.DeadlineExceeded: 504, codes.NotFound: 404} {
		w := httptest.NewRecorder()
		utils.HandleResponseErr(w, slog.Default(), "operation", status.Error(c, "private details"))
		if w.Code != want || strings.Contains(w.Body.String(), "private") {
			t.Fatal(c, w.Body)
		}
	}
}
