// 목적: R8 위반 예제
// 작업: S01  |  연관: internal/archtest/archtest_test.go
package pg

const qBad = `SELECT d.id FROM batch.batch b JOIN deviation.deviation d ON d.batch_id = b.id`
