// 목적: Vite 빌드·개발 서버·Vitest 설정.
// 기능: React 플러그인, 경로 별칭 '@/' = src/, Vitest(jsdom + 공용 setup).
// 도메인: PL 플랫폼(화면)  |  작업: S01  |  연관: web/tsconfig.app.json(paths), web/src/shared/test/setup.ts
import react from '@vitejs/plugin-react'
import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/shared/test/setup.ts'],
  },
})
