// 목적: 앱 셸 — 머리글(제품 이름·API 상태)과 본문 자리(Outlet).
// 기능: 역할별 영역 메뉴(op·verify·qa·admin)와 로그인 상태는 T-ID01에서 추가.
// 도메인: PL 플랫폼(화면)  |  작업: S01, T-PL01  |  연관: web/src/app/router.tsx, web/src/app/HealthBadge.tsx
import { Outlet } from 'react-router'
import { HealthBadge } from '@/app/HealthBadge'

export function AppShell() {
  return (
    <div>
      <header>
        <h1>PharmMES</h1>
        <HealthBadge />
      </header>
      <main>
        <Outlet />
      </main>
    </div>
  )
}
