// 목적: MES API 실행 파일 진입점.
// 기능: 설정(환경 변수) → DB 풀 → bootstrap 조립 → 라우터(/healthz·/readyz) → HTTP 서버, SIGINT/SIGTERM에 우아한 종료.
// 하위 명령 'seed'는 bootstrap.Seed(각 컨텍스트 시드, 앱 명령 경유 — D05 결정 2)를 실행한다.
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: internal/bootstrap/bootstrap.go, internal/platform/httpx, internal/platform/db, .env.example
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/bootstrap"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/platform/db"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/platform/httpx"
)

type config struct {
	Env      string // local | ci | prod
	HTTPAddr string
	DBURL    string
}

func loadConfig() (config, error) {
	c := config{Env: getenv("MES_ENV", "local"), HTTPAddr: getenv("MES_HTTP_ADDR", ":8080"), DBURL: os.Getenv("MES_DB_URL")}
	if c.DBURL == "" {
		return c, errors.New("MES_DB_URL이 없음 (.env.example 참고)")
	}
	return c, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func newLogger(env string) *slog.Logger {
	if env == "local" {
		return slog.New(slog.NewTextHandler(os.Stdout, nil))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "mes-api:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	log := newLogger(cfg.Env)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	app := bootstrap.Build()

	if len(args) > 0 {
		switch args[0] {
		case "seed":
			return app.Seed(ctx)
		default:
			return fmt.Errorf("알 수 없는 하위 명령 %q (사용: mes-api [seed])", args[0])
		}
	}

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpx.NewRouter(httpx.Options{Logger: log, Ready: pool}),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.HTTPAddr, "env", cfg.Env)
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Info("shutting down")
		shutCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			return err
		}
	}
	return nil
}
