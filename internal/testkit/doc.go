// 목적: 시험 전용 도구(NewDB, FakeClock, Seed, AssertAudit, AssertBlocked). 운영 코드 import 금지(R5). 앱 조립을 모른다 — 컨텍스트 내부 시험이 import해도 순환이 생기지 않게.
// 기능: (이 패키지를 채우는 작업에서 구체화)
// 도메인: PL 플랫폼  |  작업: S01(골격)  |  연관: docs/design/09-test-plan.md §5
package testkit
