// 목적: 앱 라우터. 각 화면 도메인의 공개면(routes)을 모아 앱 셸 아래에 등록한다.
// 기능: domainRoutes = 13개 도메인 routes 목록(도메인 추가 시 여기 한 줄). 역할 가드·영역 메뉴는 T-ID01.
// 도메인: PL 플랫폼(화면)  |  작업: S01  |  연관: web/src/domains/*/index.ts, web/src/app/AppShell.tsx
import { createBrowserRouter, type RouteObject } from 'react-router'
import { AppShell } from '@/app/AppShell'
import { routes as auditRoutes } from '@/domains/audit'
import { routes as identityRoutes } from '@/domains/identity'
import { routes as recipeRoutes } from '@/domains/recipe'
import { routes as batchRoutes } from '@/domains/batch'
import { routes as materialRoutes } from '@/domains/material'
import { routes as dispensingRoutes } from '@/domains/dispensing'
import { routes as equipmentRoutes } from '@/domains/equipment'
import { routes as holdtimeRoutes } from '@/domains/holdtime'
import { routes as qualityRoutes } from '@/domains/quality'
import { routes as deviationRoutes } from '@/domains/deviation'
import { routes as genealogyRoutes } from '@/domains/genealogy'
import { routes as linesimRoutes } from '@/domains/linesim'
import { routes as reviewRoutes } from '@/domains/review'

export const domainRoutes: Record<string, RouteObject[]> = {
  audit: auditRoutes,
  identity: identityRoutes,
  recipe: recipeRoutes,
  batch: batchRoutes,
  material: materialRoutes,
  dispensing: dispensingRoutes,
  equipment: equipmentRoutes,
  holdtime: holdtimeRoutes,
  quality: qualityRoutes,
  deviation: deviationRoutes,
  genealogy: genealogyRoutes,
  linesim: linesimRoutes,
  review: reviewRoutes,
}

export const appRoutes: RouteObject[] = [
  { path: '/', element: <AppShell />, children: Object.values(domainRoutes).flat() },
]

export const router = createBrowserRouter(appRoutes)
