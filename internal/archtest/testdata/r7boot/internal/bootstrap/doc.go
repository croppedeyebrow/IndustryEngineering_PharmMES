// 목적: archtest 자가 시험용 가짜 패키지
// 작업: S01  |  연관: internal/archtest/archtest_test.go
package bootstrap

import (
	_ "example.com/fx/internal/batch"
	_ "example.com/fx/internal/recipe"
)
