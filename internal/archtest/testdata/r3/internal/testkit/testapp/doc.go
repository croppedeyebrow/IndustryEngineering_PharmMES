// 목적: archtest 자가 시험용 가짜 패키지 (앱 전체 조립은 testapp만)
// 작업: S01  |  연관: internal/archtest/archtest_test.go
package testapp

import (
	_ "example.com/fx/internal/batch/contract"
	_ "example.com/fx/internal/bootstrap"
)
