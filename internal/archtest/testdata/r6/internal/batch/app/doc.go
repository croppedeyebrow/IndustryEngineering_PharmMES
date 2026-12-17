// 목적: archtest 자가 시험용 가짜 패키지
// 작업: S01  |  연관: internal/archtest/archtest_test.go
package app

import (
	_ "example.com/fx/internal/batch/domain"
	_ "example.com/fx/internal/platform/db"
	_ "example.com/fx/internal/recipe/contract"
)
