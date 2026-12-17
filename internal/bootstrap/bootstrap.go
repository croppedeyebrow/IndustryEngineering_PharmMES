// 목적: 앱 조립 지점(Composition Root). 14개 업무 컨텍스트 Module을 만들고 서로의 contract 구현을 연결한다.
// 기능: Build()가 조립된 App을 돌려준다. cmd/mes-api(운영)와 internal/testkit/testapp(시나리오·API 시험)이 같은 조립을 쓴다.
// 컨텍스트 루트(module.go 패키지)를 import할 수 있는 곳은 여기와 cmd/**뿐이다(R7). DI 프레임워크 없음.
// 도메인: PL 플랫폼  |  작업: S01(골격) → T-PL01(DB·HTTP 연결)  |  연관: cmd/mes-api/main.go, internal/testkit/testapp, ARCHITECTURE.md
package bootstrap

import (
	"context"

	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/audit"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/batch"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/deviation"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/dispensing"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/equipment"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/genealogy"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/holdtime"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/identity"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/linesim"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/material"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/quality"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/recipe"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/review"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/signature"
)

// App은 조립된 애플리케이션이다. (HTTP 라우터·DB 풀·디스패처는 T-PL01/T-PL02에서 추가)
type App struct {
	Audit      *audit.Module
	Identity   *identity.Module
	Signature  *signature.Module
	Recipe     *recipe.Module
	Batch      *batch.Module
	Material   *material.Module
	Dispensing *dispensing.Module
	Equipment  *equipment.Module
	HoldTime   *holdtime.Module
	Quality    *quality.Module
	Deviation  *deviation.Module
	Genealogy  *genealogy.Module
	LineSim    *linesim.Module
	Review     *review.Module
}

// Build는 모든 컨텍스트를 조립한다. 지금은 빈 의존성으로 만들기만 한다.
func Build() *App {
	return &App{
		Audit:      audit.New(audit.Deps{}),
		Identity:   identity.New(identity.Deps{}),
		Signature:  signature.New(signature.Deps{}),
		Recipe:     recipe.New(recipe.Deps{}),
		Batch:      batch.New(batch.Deps{}),
		Material:   material.New(material.Deps{}),
		Dispensing: dispensing.New(dispensing.Deps{}),
		Equipment:  equipment.New(equipment.Deps{}),
		HoldTime:   holdtime.New(holdtime.Deps{}),
		Quality:    quality.New(quality.Deps{}),
		Deviation:  deviation.New(deviation.Deps{}),
		Genealogy:  genealogy.New(genealogy.Deps{}),
		LineSim:    linesim.New(linesim.Deps{}),
		Review:     review.New(review.Deps{}),
	}
}

// Seed는 데모·시험용 합성 데이터를 각 컨텍스트의 앱 명령으로 넣는다(SQL 직접 입력 금지 — D05 결정 2).
// 컨텍스트 작업(T-RC01·T-MT01·T-EQ01·T-ID01 …)이 여기에 자기 시드 호출을 추가한다. 지금은 비어 있다.
func (a *App) Seed(ctx context.Context) error {
	_ = ctx
	return nil
}
