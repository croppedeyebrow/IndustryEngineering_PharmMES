// 목적: go test를 task.ps1 없이(IDE 등) 직접 돌려도 .env 설정을 쓰게 한다.
// 기능: 모듈 루트의 .env를 읽어 아직 설정되지 않은 환경 변수만 채운다(KEY=VALUE, # 주석). 한 번만 실행.
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: .env.example, scripts/task.ps1
package testkit

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var dotEnvOnce sync.Once

func loadDotEnv() {
	dotEnvOnce.Do(func() {
		root, err := moduleRoot()
		if err != nil {
			return
		}
		f, err := os.Open(filepath.Join(root, ".env"))
		if err != nil {
			return
		}
		defer func() { _ = f.Close() }()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			k = strings.TrimSpace(k)
			if _, set := os.LookupEnv(k); !set {
				_ = os.Setenv(k, strings.Trim(strings.TrimSpace(v), `"'`))
			}
		}
	})
}
