// 목적: 라우터가 화면 도메인 13개를 모두 등록하고, 앱 셸이 헤더와 API 상태를 그리는지 확인한다(T-PL01 §8 화면).
// 기능: domainRoutes 키 목록 검사(도메인 누락 방지) + 메모리 라우터로 AppShell 렌더링, /healthz 정상·실패 표시(MSW).
// 도메인: PL 플랫폼(화면)  |  작업: S01, T-PL01  |  연관: web/src/app/router.tsx, web/src/app/HealthBadge.tsx
import { render, screen } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { describe, expect, it } from 'vitest'
import { appRoutes, domainRoutes } from '@/app/router'
import { server } from '@/shared/test/msw/server'

function renderApp() {
  render(<RouterProvider router={createMemoryRouter(appRoutes, { initialEntries: ['/'] })} />)
}

describe('앱 라우터', () => {
  it('화면 도메인 13개를 모두 등록한다', () => {
    expect(Object.keys(domainRoutes).sort()).toEqual(
      ['audit', 'batch', 'deviation', 'dispensing', 'equipment', 'genealogy', 'holdtime', 'identity', 'linesim', 'material', 'quality', 'recipe', 'review'],
    )
  })

  it('루트 경로에서 앱 셸 헤더와 API 정상 상태를 그린다', async () => {
    renderApp()
    expect(screen.getByRole('heading', { name: 'PharmMES' })).toBeInTheDocument()
    expect(await screen.findByText('API 정상')).toBeInTheDocument()
  })

  it('API가 응답하지 않으면 연결 안 됨을 표시한다', async () => {
    server.use(http.get('/healthz', () => new HttpResponse(null, { status: 503 })))
    renderApp()
    expect(await screen.findByText('API 연결 안 됨')).toBeInTheDocument()
  })
})
