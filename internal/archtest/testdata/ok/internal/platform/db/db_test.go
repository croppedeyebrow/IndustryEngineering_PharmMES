// 목적: platform 시험 코드의 testkit import는 허용(R6 예외, R5 시험 예외)
// 작업: T-PL01  |  연관: internal/archtest/archtest_test.go
package db_test

import (
	_ "example.com/fx/internal/testkit"
)
