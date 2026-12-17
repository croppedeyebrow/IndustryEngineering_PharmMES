// 목적: R8 위반 예제
// 작업: S01  |  연관: internal/archtest/archtest_test.go
package db

const qBad = "UPDATE batch.batch SET state = $1"
