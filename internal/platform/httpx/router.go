// 목적: 앱 라우터와 공통 미들웨어.
// 기능: 요청 ID(받은 X-Request-Id를 쓰거나 새로 만들어 응답 헤더에 넣음) → 접근 로그(slog) → 패닉 복구(500 JSON) 순서로 감싼다.
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: internal/platform/httpx/health.go, cmd/mes-api/main.go
package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// HeaderRequestID는 요청 추적 헤더 이름이다.
const HeaderRequestID = "X-Request-Id"

type ctxKey struct{}

// RequestID는 요청 컨텍스트의 요청 ID를 돌려준다(없으면 "").
func RequestID(ctx context.Context) string {
	s, _ := ctx.Value(ctxKey{}).(string)
	return s
}

// Options는 라우터 생성 옵션이다.
type Options struct {
	Logger *slog.Logger // nil이면 slog.Default()
	Ready  Pinger       // /readyz가 확인할 의존성(DB 풀)
}

// NewRouter는 공통 미들웨어와 헬스체크가 붙은 라우터를 만든다.
func NewRouter(o Options) chi.Router {
	log := o.Logger
	if log == nil {
		log = slog.Default()
	}
	r := chi.NewRouter()
	r.Use(requestID, accessLog(log), recoverer(log))
	r.Get("/healthz", Health)
	r.Get("/readyz", Ready(o.Ready))
	return r
}

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(HeaderRequestID)
		if id == "" || len(id) > 128 {
			id = newID()
		}
		w.Header().Set(HeaderRequestID, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	})
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// Flush는 SSE(T-HT01)를 위해 Flusher를 통과시킨다.
func (s *statusWriter) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func accessLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			next.ServeHTTP(sw, r)
			log.LogAttrs(r.Context(), slog.LevelInfo, "http",
				slog.String("method", r.Method), slog.String("path", r.URL.Path),
				slog.Int("status", sw.status), slog.Duration("dur", time.Since(start)),
				slog.String("request_id", RequestID(r.Context())))
		})
	}
}

func recoverer(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if p := recover(); p != nil {
					if p == http.ErrAbortHandler {
						panic(p)
					}
					log.ErrorContext(r.Context(), "panic", slog.Any("panic", p), slog.String("request_id", RequestID(r.Context())))
					// problem+json 형식은 T-PL02에서 platform/problem으로 바꾼다.
					writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "error", "requestId": RequestID(r.Context())})
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
