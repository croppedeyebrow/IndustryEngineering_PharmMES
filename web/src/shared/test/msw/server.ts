// 목적: 시험용 MSW 서버 인스턴스(Node).
// 기능: setup.ts가 시작·초기화·종료를 맡고, 시험은 server.use로 응답을 바꾼다.
// 도메인: PL 플랫폼(화면)  |  작업: T-PL01  |  연관: web/src/shared/test/msw/handlers.ts
import { setupServer } from 'msw/node'
import { handlers } from './handlers'

export const server = setupServer(...handlers)
