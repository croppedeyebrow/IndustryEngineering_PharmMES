// 목적: 아키텍처 경계(R1~R8)를 실제 저장소에 대해 검사하고, 검사기 자체가 규칙마다 위반을 잡는지 자가 시험한다.
// 기능: TestPL_ArchBoundaries = 저장소 전체 검사(CI에서 항상 실행, -count=1 필수).
// TestPL_ArchSelfTest_* = testdata/ 가짜 모듈(규칙당 1개 위반)로 검사기가 정확한 규칙을 보고하는지 확인.
// 도메인: PL 플랫폼  |  작업: S01  |  연관: internal/archtest/archtest.go, ARCHITECTURE.md, docs/tasks/00_프로젝트초기설정_아키텍처폴더구조.md §5
package archtest

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestPL_ArchBoundaries(t *testing.T) {
	root, err := ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	vs, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vs {
		t.Error(v.String())
	}
}

func TestPL_ArchSelfTest_CleanModuleHasNoViolations(t *testing.T) {
	vs := checkFixture(t, "ok")
	for _, v := range vs {
		t.Errorf("정상 모듈에서 위반이 나오면 안 됨: %s", v)
	}
}

func TestPL_ArchSelfTest_DetectsEachRule(t *testing.T) {
	cases := []struct {
		fixture string
		want    string // 기대 규칙 (정확히 이 규칙 하나만 나와야 함)
		mention string // 메시지에 들어 있어야 할 경로 조각
	}{
		{"r1", "R1", "batch/domain"},
		{"r2", "R2", "recipe/app"},
		{"r2test", "R2", "recipe/app"}, // 시험 파일 import도 검사(D-S01 결정 3)
		{"r3", "R3", "batch/contract"},
		{"r4", "R4", "batch/adapter/pg"},
		{"r5", "R5", "testkit"},
		{"r5platform", "R5", "platform/db"}, // platform 운영 코드의 testkit은 R6이 아니라 R5
		{"r6", "R6", "platform/db"},
		{"r7", "R7", "recipe/adapter/http"},
		{"r7boot", "R7", "bootstrap"},
		{"r8", "R8", "deviation.deviation"},
		{"r8platform", "R8", "batch.batch"},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			vs := checkFixture(t, c.fixture)
			rules := map[string]bool{}
			for _, v := range vs {
				rules[v.Rule] = true
			}
			got := keys(rules)
			if len(got) != 1 || got[0] != c.want {
				t.Fatalf("규칙 = %v, 기대 [%s]\n위반: %v", got, c.want, vs)
			}
			found := false
			for _, v := range vs {
				if strings.Contains(v.Msg, c.mention) {
					found = true
				}
			}
			if !found {
				t.Errorf("메시지에 %q가 없음: %v", c.mention, vs)
			}
		})
	}
}

func checkFixture(t *testing.T, name string) []Violation {
	t.Helper()
	vs, err := Check(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return vs
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
