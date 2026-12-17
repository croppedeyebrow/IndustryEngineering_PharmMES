// 목적: 화면 진입점. React 루트에 라우터를 붙인다.
// 기능: StrictMode + RouterProvider. 전역 Provider(인증·데이터)는 T-ID01 이후 추가.
// 도메인: PL 플랫폼(화면)  |  작업: S01  |  연관: web/src/app/router.tsx
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from 'react-router'
import { router } from '@/app/router'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>,
)
