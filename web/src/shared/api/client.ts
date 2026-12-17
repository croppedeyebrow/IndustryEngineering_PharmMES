// 목적: API 호출 공용 래퍼 — 기본 URL, JSON, 요청 ID 헤더.
// 기능: apiGet<T>(path)가 X-Request-Id를 붙여 GET하고 JSON을 돌려준다. 실패 응답은 ApiError(status)로 던진다.
// problem+json(blockReasons) 해석은 T-PL02에서 shared/api/problem.ts로 추가한다.
// 도메인: PL 플랫폼(화면)  |  작업: T-PL01  |  연관: web/vite.config.ts(개발 프록시), internal/platform/httpx/router.go
export class ApiError extends Error {
  readonly status: number
  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

/** API 기본 주소: VITE_API_BASE가 없으면 현재 출처(개발 서버는 /api·/healthz를 :8080으로 프록시). */
function baseUrl(): string {
  return import.meta.env.VITE_API_BASE ?? window.location.origin
}

export async function apiGet<T>(path: string, init?: { signal?: AbortSignal }): Promise<T> {
  const res = await fetch(new URL(path, baseUrl()), {
    method: 'GET',
    headers: { Accept: 'application/json', 'X-Request-Id': crypto.randomUUID() },
    signal: init?.signal,
  })
  if (!res.ok) {
    throw new ApiError(res.status, `${res.status} ${res.statusText}`)
  }
  return (await res.json()) as T
}
