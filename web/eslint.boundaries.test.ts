// @vitest-environment node
// 목적: 화면 도메인 경계 규칙(S01 §4)이 실제로 lint 에러를 내는지 자가 시험한다.
// 기능: ESLint API로 가상 파일 경로의 코드 조각을 lint해 위반은 에러, 허용 경로는 에러 0인지 확인.
// 도메인: PL 플랫폼(화면)  |  작업: S01  |  연관: web/eslint.config.js, ARCHITECTURE.md
import { ESLint } from 'eslint';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const cwd = fileURLToPath(new URL('.', import.meta.url));
const eslint = new ESLint({ cwd });

const BOUNDARY_RULES = ['no-restricted-imports', 'pharmmes/domain-boundary'];

async function boundaryErrors(filePath: string, code: string): Promise<string[]> {
  const [result] = await eslint.lintText(code, { filePath });
  return result.messages
    .filter((m) => m.ruleId !== null && BOUNDARY_RULES.includes(m.ruleId))
    .map((m) => `${m.ruleId}: ${m.message}`);
}

describe('화면 도메인 경계', () => {
  const violations: [string, string, string][] = [
    ['shared → domains (별칭)', 'src/shared/ui/Badge.tsx', "import { routes } from '@/domains/batch';\nexport const x = routes;\n"],
    ['shared → app (별칭)', 'src/shared/ui/Badge.tsx', "import { router } from '@/app/router';\nexport const x = router;\n"],
    ['shared → domains (상대 경로)', 'src/shared/ui/Badge.tsx', "import { routes } from '../../domains/batch';\nexport const x = routes;\n"],
    ['도메인 → 다른 도메인 깊은 경로', 'src/domains/batch/pages/StepPage.tsx', "import { x } from '@/domains/recipe/api';\nexport const y = x;\n"],
    ['도메인 → 다른 도메인 (상대 경로)', 'src/domains/batch/pages/StepPage.tsx', "import { x } from '../../recipe/api';\nexport const y = x;\n"],
    ['app → 도메인 깊은 경로', 'src/app/router.tsx', "import { routes } from '@/domains/batch/routes';\nexport const y = routes;\n"],
  ];
  for (const [name, file, code] of violations) {
    it(`위반: ${name}`, async () => {
      expect(await boundaryErrors(file, code)).not.toHaveLength(0);
    });
  }

  const allowed: [string, string, string][] = [
    ['도메인 → 다른 도메인 공개면', 'src/domains/batch/pages/StepPage.tsx', "import { routes } from '@/domains/recipe';\nexport const y = routes;\n"],
    ['도메인 안 상대 경로', 'src/domains/batch/pages/StepPage.tsx', "import { routes } from '../routes';\nexport const y = routes;\n"],
    ['app → 도메인 공개면', 'src/app/router.tsx', "import { routes } from '@/domains/batch';\nexport const y = routes;\n"],
    ['도메인 → shared', 'src/domains/batch/pages/StepPage.tsx', "import { x } from '@/shared/api/client';\nexport const y = x;\n"],
  ];
  for (const [name, file, code] of allowed) {
    it(`허용: ${name}`, async () => {
      expect(await boundaryErrors(file, code)).toEqual([]);
    });
  }
});
