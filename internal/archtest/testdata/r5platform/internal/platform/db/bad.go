// 목적: R5 위반 예제 — platform 운영 코드가 testkit을 import
// 작업: T-PL01  |  연관: internal/archtest/archtest_test.go
package db

import (
	_ "example.com/fx/internal/testkit"
)
