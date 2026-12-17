// 목적: platform은 platform 스키마만
// 작업: S01  |  연관: internal/archtest/archtest_test.go
package db

const qOutbox = "INSERT INTO platform.outbox (id) VALUES ($1)"
