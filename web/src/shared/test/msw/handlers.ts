// 목적: 화면 시험용 기본 API 모의 응답(MSW).
// 기능: 정상 상태 기본값만 둔다. 시험마다 server.use(...)로 덮어쓴다.
// 도메인: PL 플랫폼(화면)  |  작업: T-PL01  |  연관: web/src/shared/test/setup.ts
import { http, HttpResponse } from 'msw'

export const handlers = [
  http.get('/healthz', () => HttpResponse.json({ status: 'ok' })),
]
