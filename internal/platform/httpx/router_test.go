// 목적: 라우터·공통 미들웨어와 헬스체크 시험(T-PL01 §8).
// 기능: /healthz 200, /readyz는 DB ping 실패 시 503·성공 시 200, 요청 ID 왕복, 패닉 복구 500.
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: internal/platform/httpx/router.go, internal/platform/httpx/health.go
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/platform/db"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func serve(t *testing.T, h http.Handler, method, path string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func bodyStatus(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var b struct{ Status string }
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatalf("JSON 아님: %q (%v)", rec.Body.String(), err)
	}
	return b.Status
}

func TestPL_Health_ReturnsOK(t *testing.T) {
	rec := serve(t, NewRouter(Options{Ready: fakePinger{}}), http.MethodGet, "/healthz", nil)
	if rec.Code != http.StatusOK || bodyStatus(t, rec) != "ok" {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestPL_Ready_FailsWithoutDB(t *testing.T) {
	// 아무도 듣지 않는 포트의 실제 pgx 풀 — 연결 실패가 503으로 나와야 한다.
	pool, err := db.NewPool(context.Background(), "postgres://mes_app:x@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	rec := serve(t, NewRouter(Options{Ready: pool}), http.MethodGet, "/readyz", nil)
	if rec.Code != http.StatusServiceUnavailable || bodyStatus(t, rec) != "unavailable" {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestPL_Ready_OKWhenPingSucceeds(t *testing.T) {
	rec := serve(t, NewRouter(Options{Ready: fakePinger{}}), http.MethodGet, "/readyz", nil)
	if rec.Code != http.StatusOK || bodyStatus(t, rec) != "ready" {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	rec = serve(t, NewRouter(Options{Ready: fakePinger{err: errors.New("down")}}), http.MethodGet, "/readyz", nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("ping 실패인데 %d", rec.Code)
	}
}

func TestPL_Router_RequestIDEchoedOrGenerated(t *testing.T) {
	r := NewRouter(Options{Ready: fakePinger{}})
	rec := serve(t, r, http.MethodGet, "/healthz", map[string]string{"X-Request-Id": "req-123"})
	if got := rec.Header().Get("X-Request-Id"); got != "req-123" {
		t.Errorf("받은 요청 ID를 돌려줘야 함: %q", got)
	}
	rec = serve(t, r, http.MethodGet, "/healthz", nil)
	if rec.Header().Get("X-Request-Id") == "" {
		t.Error("요청 ID가 없으면 만들어야 함")
	}
}

func TestPL_Router_RecoversPanic_Returns500(t *testing.T) {
	r := NewRouter(Options{Ready: fakePinger{}})
	r.Get("/boom", func(http.ResponseWriter, *http.Request) { panic("boom") })
	rec := serve(t, r, http.MethodGet, "/boom", nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("패닉은 500이어야 함: %d", rec.Code)
	}
	if rec.Header().Get("X-Request-Id") == "" {
		t.Error("500 응답에도 요청 ID가 있어야 함(로그 추적)")
	}
}
