# ADR-005: 화면 기술 — TypeScript + React + Vite

상태: 채택
날짜: 2026-12-16
연관: C03(웹 폴더 구조), S01, T-ID01(화면 셸)

## 맥락
- 작업자 화면(착수·칭량·IPC), QA 화면(검토·승인), 서명 모달, 보관 시간 카운트다운(SSE — ADR-003).
- 서명된 기록 표시 요구 — REQ-SG-003, 검토 예외 목록 — REQ-RV-001.
- 화면 E2E로 시나리오 ①~⑦을 시연(T-OP03), 단위 시험 필요.
- 포트폴리오: 채용 시장에서 읽히는 기술.

## 선택지
| 선택지 | 장점 | 단점 |
|---|---|---|
| A. React + Vite + TypeScript (+ Vitest, Testing Library, Playwright) | 생태계·자료·채용 수요가 가장 큼, 시험 도구 성숙 | 상태 관리·폼 라이브러리 선택이 따로 필요 |
| B. SvelteKit | 코드가 적고 빠름 | 생태계·채용 수요가 작음, SSR 프레임워크라 Go API와 역할이 겹침 |
| C. Vue 3 + Vite | 학습 곡선 완만 | 국내외 채용 수요가 React보다 작음 |

## 결정
**TypeScript + React + Vite로 SPA를 만들고, 시험은 Vitest·Testing Library(단위)와 Playwright(E2E)로 한다.**

## 결과
- 좋아지는 것: 도메인별 폴더(`web/src/<ctx>`) + ESLint 경계 규칙(S01)으로 백엔드 컨텍스트 구조와 일치.
- 감수하는 것: 서버 상태·폼 라이브러리 선택(구현 작업에서 최소한으로).
- 다시 볼 조건: 화면 수가 늘어 라우팅·데이터 로딩이 복잡해지면 프레임워크(React Router 데이터 API 등) 도입 검토.
