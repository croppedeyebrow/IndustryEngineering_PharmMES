// 목적: 앱 셸 — 머리글과 본문 자리(Outlet).
// 기능: 지금은 제품 이름과 Outlet만. 역할별 영역 메뉴(op·verify·qa·admin)와 로그인 상태는 T-ID01.
// 도메인: PL 플랫폼(화면)  |  작업: S01  |  연관: web/src/app/router.tsx
import { Outlet } from 'react-router'

export function AppShell() {
  return (
    <div>
      <header>
        <h1>PharmMES</h1>
      </header>
      <main>
        <Outlet />
      </main>
    </div>
  )
}
