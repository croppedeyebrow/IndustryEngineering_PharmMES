// 목적: MES API 실행 파일 진입점.
// 기능: internal/bootstrap으로 앱을 조립한다. 서버 기동·설정·종료 처리는 T-PL01에서 추가.
// 도메인: PL 플랫폼  |  작업: S01(골격) → T-PL01  |  연관: internal/bootstrap/bootstrap.go
package main

import "github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/bootstrap"

func main() {
	_ = bootstrap.Build()
}
