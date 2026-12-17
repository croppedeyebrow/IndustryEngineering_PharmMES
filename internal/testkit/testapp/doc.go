// 목적: 앱 전체를 httptest 서버로 조립(NewApp, DispatchAll). internal/bootstrap을 호출한다. 외부 시험 패키지(*_test)·tests/**에서만 쓴다(내부 시험에서 쓰면 import 순환).
// 기능: (이 패키지를 채우는 작업에서 구체화)
// 도메인: PL 플랫폼  |  작업: S01(골격)  |  연관: internal/bootstrap, docs/design/09-test-plan.md §5 (T-PL02)
package testapp
