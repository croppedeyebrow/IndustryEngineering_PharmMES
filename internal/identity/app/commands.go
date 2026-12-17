// 목적: ID 식별인증 명령 서비스(상태 변경).
// 기능: 업무 변경 + 감사 + outbox를 같은 트랜잭션에서. 유스케이스가 커지면 파일 하나씩(scripts/new-usecase.ps1).
// 도메인: ID 식별인증  |  작업: S01(골격)  |  연관: internal/identity/app/ports.go
package app
