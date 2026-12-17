// 목적: 조립 지점이 14개 컨텍스트를 빠짐없이 만드는지 확인한다.
// 기능: Build() 결과의 모든 Module 필드가 nil이 아님을 reflect로 검사(컨텍스트 추가 시 누락 방지).
// 도메인: PL 플랫폼  |  작업: S01  |  연관: internal/bootstrap/bootstrap.go
package bootstrap

import (
	"reflect"
	"testing"
)

func TestPL_BootstrapBuildsAllContexts(t *testing.T) {
	app := reflect.ValueOf(Build()).Elem()
	if n := app.NumField(); n != 14 {
		t.Fatalf("컨텍스트 수 = %d, 기대 14", n)
	}
	for i := 0; i < app.NumField(); i++ {
		if app.Field(i).IsNil() {
			t.Errorf("%s 가 조립되지 않음", app.Type().Field(i).Name)
		}
	}
}
