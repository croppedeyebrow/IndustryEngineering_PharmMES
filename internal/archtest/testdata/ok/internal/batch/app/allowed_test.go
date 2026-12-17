// 목적: 시험 코드의 testkit import는 허용(R5 예외)
// 작업: S01  |  연관: internal/archtest/archtest_test.go
package app

import (
	_ "example.com/fx/internal/testkit"
)
