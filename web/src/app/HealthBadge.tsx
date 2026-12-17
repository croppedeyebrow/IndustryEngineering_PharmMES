// 목적: 앱 셸 머리글의 API 상태 표시(T-PL01 §7).
// 기능: 처음 그릴 때 /healthz를 한 번 호출해 "확인 중" → "API 정상" / "API 연결 안 됨"을 보여 준다. 언마운트 시 요청 취소.
// 도메인: PL 플랫폼(화면)  |  작업: T-PL01  |  연관: web/src/shared/api/client.ts, web/src/app/AppShell.tsx
import { useEffect, useState } from 'react'
import { apiGet } from '@/shared/api/client'

type Health = 'checking' | 'ok' | 'down'

const LABEL: Record<Health, string> = { checking: '확인 중', ok: 'API 정상', down: 'API 연결 안 됨' }

export function HealthBadge() {
  const [health, setHealth] = useState<Health>('checking')
  useEffect(() => {
    const ctrl = new AbortController()
    apiGet<{ status: string }>('/healthz', { signal: ctrl.signal })
      .then((b) => setHealth(b.status === 'ok' ? 'ok' : 'down'))
      .catch(() => {
        if (!ctrl.signal.aborted) setHealth('down')
      })
    return () => ctrl.abort()
  }, [])
  return (
    <span role="status" data-health={health}>
      {LABEL[health]}
    </span>
  )
}
