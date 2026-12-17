// 목적: Vitest 공용 준비 — DOM 단언(toBeInTheDocument 등) 등록.
// 기능: jest-dom 매처를 expect에 직접 등록(jest-dom/vitest 자동 등록 진입점은 Vitest 5에서 러너 초기화 전에 실행돼 실패함).
// 타입 보강은 type-only import로만 가져온다. MSW 서버 시작·정리는 API를 쓰는 첫 화면 작업(T-ID01)에서 추가.
// 도메인: PL 플랫폼(화면)  |  작업: S01  |  연관: web/vite.config.ts, web/src/shared/test/msw/
import type {} from '@testing-library/jest-dom/vitest'
import * as matchers from '@testing-library/jest-dom/matchers'
import { expect } from 'vitest'

expect.extend(matchers)
