// 목적: 아키텍처 경계 규칙 R1~R8(S01 §5, C03)을 실제 import 그래프와 SQL 문자열로 검사하는 검사기.
// 기능: Check(root)는 root 모듈에서 `go list -e -json ./...`을 실행해 운영·시험 import를 모두 읽고,
// adapter/pg·platform의 Go 문자열 상수 중 SQL에서 다른 스키마 참조를 찾아 위반 목록을 돌려준다.
// 규칙 판정 순서가 곧 우선순위다(한 import는 가장 먼저 걸린 규칙 하나로만 보고).
// 도메인: PL 플랫폼  |  작업: S01  |  연관: internal/archtest/archtest_test.go, ARCHITECTURE.md, docs/design/08-erd.md(스키마 15개)
package archtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Violation은 규칙 위반 하나다.
type Violation struct {
	Rule string // R1~R8
	Msg  string
}

func (v Violation) String() string { return v.Rule + " " + v.Msg }

// schemas는 DB 스키마 이름(= 컨텍스트 패키지 이름, 08-erd §1~§15).
var schemas = []string{
	"platform", "audit", "identity", "signature", "recipe", "batch", "material", "dispensing",
	"equipment", "holdtime", "quality", "deviation", "genealogy", "linesim", "review",
}

// 컨텍스트가 아닌 internal 최상위 패키지.
const (
	ctxPlatform  = "platform"
	ctxTestkit   = "testkit"
	ctxBootstrap = "bootstrap"
)

type goPkg struct {
	ImportPath   string
	Dir          string
	GoFiles      []string
	Imports      []string
	TestImports  []string
	XTestImports []string
}

// ModuleRoot는 현재 작업 디렉터리가 속한 Go 모듈의 루트를 돌려준다.
func ModuleRoot() (string, error) {
	out, err := goCmd("", "env", "GOMOD")
	if err != nil {
		return "", err
	}
	gomod := strings.TrimSpace(out)
	if gomod == "" || gomod == os.DevNull {
		return "", fmt.Errorf("go.mod를 찾지 못함")
	}
	return filepath.Dir(gomod), nil
}

// Check는 root 모듈의 경계 위반을 모두 모아 돌려준다(정렬됨).
func Check(root string) ([]Violation, error) {
	modOut, err := goCmd(root, "list", "-m")
	if err != nil {
		return nil, err
	}
	mod := strings.TrimSpace(modOut)
	pkgs, err := listPackages(root)
	if err != nil {
		return nil, err
	}
	in := mod + "/internal/"

	isRoot := map[string]bool{} // module.go를 가진 컨텍스트 루트
	for _, p := range pkgs {
		for _, f := range p.GoFiles {
			if f == "module.go" {
				isRoot[p.ImportPath] = true
			}
		}
	}

	var vs []Violation
	seen := map[string]bool{}
	add := func(rule, format string, a ...any) {
		v := Violation{Rule: rule, Msg: fmt.Sprintf(format, a...)}
		if !seen[v.String()] {
			seen[v.String()] = true
			vs = append(vs, v)
		}
	}

	for _, p := range pkgs {
		if !strings.HasPrefix(p.ImportPath, in) {
			continue // cmd/** 등: 조립 지점이라 검사하지 않음
		}
		rel := strings.TrimPrefix(p.ImportPath, in)
		ctx, sub := split(rel)

		check := func(imp string, isTest bool) {
			if !strings.HasPrefix(imp, in) {
				return // 표준 라이브러리·외부 모듈
			}
			irel := strings.TrimPrefix(imp, in)
			ictx, isub := split(irel)
			ownSub := func(prefix string) bool { return ictx == ctx && strings.HasPrefix(isub, prefix) } // 자기 컨텍스트의 같은 층
			where := rel
			if isTest {
				where += " (시험)"
			}
			switch {
			case strings.HasPrefix(sub, "domain") && !ownSub("domain"):
				add("R1", "%s → %s (domain은 모듈 내부 import 금지)", where, irel)
			case ctx == ctxPlatform && ictx != ctxPlatform && ictx != ctxTestkit: // testkit은 업무 컨텍스트가 아님 — 운영 코드 사용은 R5가 막는다
				add("R6", "%s → %s (platform은 업무 컨텍스트 import 금지)", where, irel)
			case ictx == ctxTestkit && ctx != ctxTestkit && !isTest:
				add("R5", "%s → %s (운영 코드에서 testkit 금지)", where, irel)
			case isRoot[imp] && ctx != ctxBootstrap:
				add("R7", "%s → %s (컨텍스트 루트는 cmd·internal/bootstrap에서만)", where, irel)
			case ictx == ctxBootstrap && ctx != ctxTestkit && ctx != ctxBootstrap:
				add("R7", "%s → %s (bootstrap은 cmd·testkit에서만)", where, irel)
			case strings.HasPrefix(sub, "contract") && ictx != ctxPlatform && !ownSub("contract"):
				add("R3", "%s → %s (contract는 platform만 import)", where, irel)
			case ictx != ctx && ictx != ctxPlatform && ictx != ctxTestkit && ictx != ctxBootstrap &&
				ctx != ctxBootstrap && !strings.HasPrefix(isub, "contract"):
				add("R2", "%s → %s (다른 컨텍스트는 contract만)", where, irel)
			case ictx == ctx && strings.HasPrefix(sub, "app") && strings.HasPrefix(isub, "adapter"):
				add("R4", "%s → %s (app은 adapter import 금지)", where, irel)
			}
		}
		for _, imp := range p.Imports {
			check(imp, false)
		}
		for _, imp := range append(append([]string{}, p.TestImports...), p.XTestImports...) {
			check(imp, true)
		}

		// R8: SQL 문자열의 스키마 참조
		allowed := ""
		switch {
		case ctx == ctxPlatform:
			allowed = ctxPlatform
		case strings.HasPrefix(sub, "adapter/pg"):
			allowed = ctx
		}
		if allowed != "" {
			for _, f := range p.GoFiles {
				refs, err := foreignSchemaRefs(filepath.Join(p.Dir, f), allowed)
				if err != nil {
					return nil, err
				}
				for _, r := range refs {
					add("R8", "%s/%s:%d → %s (SQL은 자기 스키마 %s만)", rel, f, r.line, r.ref, allowed)
				}
			}
		}
	}
	sort.Slice(vs, func(i, j int) bool { return vs[i].String() < vs[j].String() })
	return vs, nil
}

var (
	sqlWord   = regexp.MustCompile(`(?i)\b(select|insert|update|delete|from|join|into)\b`)
	schemaRef = regexp.MustCompile(`\b(` + strings.Join(schemas, "|") + `)\.[a-z_][a-z0-9_]*`)
)

type ref struct {
	line int
	ref  string
}

// foreignSchemaRefs는 파일의 문자열 상수 중 SQL로 보이는 것에서 allowed 외 스키마 참조를 찾는다.
func foreignSchemaRefs(path, allowed string) ([]ref, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var out []ref
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil || !sqlWord.MatchString(s) {
			return true
		}
		for _, m := range schemaRef.FindAllStringSubmatch(s, -1) {
			if m[1] != allowed {
				out = append(out, ref{line: fset.Position(lit.Pos()).Line, ref: m[0]})
			}
		}
		return true
	})
	return out, nil
}

func split(rel string) (ctx, sub string) {
	parts := strings.SplitN(rel, "/", 2)
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

func listPackages(root string) ([]goPkg, error) {
	out, err := goCmd(root, "list", "-e", "-json", "./...")
	if err != nil {
		return nil, err
	}
	var res []goPkg
	dec := json.NewDecoder(strings.NewReader(out))
	for dec.More() {
		var p goPkg
		if err := dec.Decode(&p); err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	return res, nil
}

func goCmd(dir string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("go %s (dir=%s): %v: %s", strings.Join(args, " "), dir, err, stderr.String())
	}
	return stdout.String(), nil
}
