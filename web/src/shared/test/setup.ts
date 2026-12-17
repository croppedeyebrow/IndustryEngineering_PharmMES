// 목적: Vitest 공용 준비 — DOM 단언 등록과 MSW 모의 서버 수명 관리.
// 기능: jest-dom 매처를 expect에 직접 등록(jest-dom/vitest 자동 등록 진입점은 Vitest 5에서 러너 초기화 전에 실행돼 실패함).
// MSW는 처리기 없는 요청을 오류로 만든다 — 시험이 실제 네트워크로 새지 않게.
// 도메인: PL 플랫폼(화면)  |  작업: S01, T-PL01  |  연관: web/vite.config.ts, web/src/shared/test/msw/
import type {} from '@testing-library/jest-dom/vitest'
import * as matchers from '@testing-library/jest-dom/matchers'
import { cleanup } from '@testing-library/react'
import { afterAll, afterEach, beforeAll, expect } from 'vitest'
import { server } from './msw/server'

expect.extend(matchers)

beforeAll(() => server.listen({ onUnhandledFrame: 'error' }))
afterEach(() => {
  cleanup()
  server.resetHandlers()
})
afterAll(() => server.close())
