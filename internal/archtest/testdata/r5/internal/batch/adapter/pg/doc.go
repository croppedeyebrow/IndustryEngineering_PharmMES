// 목적: archtest 자가 시험용 가짜 패키지
// 작업: S01  |  연관: internal/archtest/archtest_test.go
package pg

import (
	_ "example.com/fx/internal/batch/app"
	_ "example.com/fx/internal/batch/domain"
)
