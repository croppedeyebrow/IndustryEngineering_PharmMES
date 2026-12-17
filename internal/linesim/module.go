// 목적: LS LineSim연동 컨텍스트 조립 지점. internal/bootstrap만 호출한다(R7).
// 기능: 의존성을 받아 app 서비스·어댑터를 만들고 라우트·구독을 등록한다. (필드는 T-PL01/T-PL02 이후 추가)
// 도메인: LS LineSim연동  |  작업: S01(골격)  |  연관: internal/bootstrap, internal/linesim/app, internal/linesim/adapter
package linesim

// Deps는 이 컨텍스트가 바깥에서 받는 의존성이다. 다른 컨텍스트 의존성은 contract 인터페이스로만 받는다.
type Deps struct{}

// Module은 조립된 컨텍스트다.
type Module struct{ deps Deps }

// New는 컨텍스트를 조립한다.
func New(d Deps) *Module { return &Module{deps: d} }
