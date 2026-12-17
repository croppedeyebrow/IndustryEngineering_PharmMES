// 목적: 자기 스키마 SQL은 허용, SQL이 아닌 문자열은 무시
// 작업: S01  |  연관: internal/archtest/archtest_test.go
package pg

const qOwn = `SELECT id, state FROM batch.batch WHERE id = $1`

const notSQL = "deviation.DeviationOpened"
