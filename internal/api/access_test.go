package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const testToken = "0123456789abcdef0123456789abcdef"

func TestAllGameRoutesRequireOperator(t *testing.T) {
	s := NewServer(ServerConfig{OperatorToken: testToken}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	for _, route := range s.router.Routes() {
		req := httptest.NewRequest(route.Method, route.Path, nil)
		rec := httptest.NewRecorder()
		s.router.ServeHTTP(rec, req)
		want := http.StatusUnauthorized
		if route.Path == "/health" {
			want = http.StatusOK
		}
		if rec.Code != want {
			t.Errorf("%s %s: %d", route.Method, route.Path, rec.Code)
		}
	}
}

func TestOperatorDeniesInvalidCredentials(t *testing.T) {
	for _, tc := range []struct {
		secret string
		auth   []string
	}{
		{testToken, []string{"Bearer wrong"}},
		{testToken, []string{"Bearer " + testToken, "Bearer " + testToken}},
		{"", []string{"Bearer "}},
	} {
		srv := NewServer(ServerConfig{OperatorToken: tc.secret}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		req := httptest.NewRequest("GET", "/api/v1/campaigns", nil)
		req.Header["Authorization"] = tc.auth
		rec := httptest.NewRecorder()
		srv.router.ServeHTTP(rec, req)
		if rec.Code != 401 {
			t.Errorf("expected unauthorized, got %d", rec.Code)
		}
	}
}
