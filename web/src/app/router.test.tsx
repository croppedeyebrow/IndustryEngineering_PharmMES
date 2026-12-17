// 목적: 라우터가 화면 도메인 13개를 모두 등록하고 앱 셸을 그리는지 확인한다.
// 기능: domainRoutes 키 목록 검사(도메인 누락 방지) + 메모리 라우터로 AppShell 렌더링.
// 도메인: PL 플랫폼(화면)  |  작업: S01  |  연관: web/src/app/router.tsx
import { render, screen } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { describe, expect, it } from 'vitest'
import { appRoutes, domainRoutes } from '@/app/router'

describe('앱 라우터', () => {
  it('화면 도메인 13개를 모두 등록한다', () => {
    expect(Object.keys(domainRoutes).sort()).toEqual(
      ['audit', 'batch', 'deviation', 'dispensing', 'equipment', 'genealogy', 'holdtime', 'identity', 'linesim', 'material', 'quality', 'recipe', 'review'],
    )
  })

  it('루트 경로에서 앱 셸을 그린다', () => {
    render(<RouterProvider router={createMemoryRouter(appRoutes, { initialEntries: ['/'] })} />)
    expect(screen.getByRole('heading', { name: 'PharmMES' })).toBeInTheDocument()
  })
})
