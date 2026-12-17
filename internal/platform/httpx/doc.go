// 목적: HTTP 공통 기반 — chi 라우터, 공통 미들웨어, 헬스체크.
// 기능: NewRouter(요청 ID·접근 로그·패닉 복구 + /healthz·/readyz). 업무 라우트는 각 컨텍스트 adapter/http가 bootstrap을 거쳐 붙인다.
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: internal/platform/httpx/router.go, internal/platform/httpx/health.go
package httpx
