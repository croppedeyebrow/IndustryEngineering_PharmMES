// 목적: 헬스체크 핸들러 — 프로세스 생존(/healthz)과 의존성 준비(/readyz).
// 기능: /healthz는 항상 200 {"status":"ok"}. /readyz는 Pinger(DB 풀)를 2초 안에 확인해 200 {"status":"ready"} 또는 503 {"status":"unavailable"}.
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: internal/platform/httpx/router.go (시작 정합성 점검은 T-BT04, superuser 검사는 T-AU02에서 추가)
package httpx

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Pinger는 준비 상태를 확인할 의존성이다(*pgxpool.Pool이 만족).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Health는 프로세스가 살아 있으면 200을 돌려준다.
func Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Ready는 p가 응답하면 200, 아니면 503을 돌려주는 핸들러를 만든다. p가 nil이면 항상 503.
func Ready(p Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := p.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
