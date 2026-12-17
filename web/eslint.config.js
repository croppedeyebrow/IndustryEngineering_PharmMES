// 목적: 화면 코드 lint 설정 + 도메인 경계 강제(S01 §4).
// 기능: ① no-restricted-imports — 별칭(@/) 경로로 shared→domains·app, 다른 도메인 깊은 경로(@/domains/<b>/*)를 막는다.
// ② pharmmes/domain-boundary(아래 작은 로컬 규칙) — 상대 경로(../)로 도메인 폴더를 벗어나 다른 도메인·app에 들어가는 것을 막는다.
// 도메인: PL 플랫폼(화면)  |  작업: S01  |  연관: web/eslint.boundaries.test.ts, ARCHITECTURE.md
import js from '@eslint/js';
import globals from 'globals';
import reactHooks from 'eslint-plugin-react-hooks';
import tseslint from 'typescript-eslint';
import path from 'node:path';

const SRC = path.resolve(import.meta.dirname, 'src');

/** src 기준 상대 경로를 '/'로 돌려준다. src 밖이면 null. */
function srcRel(abs) {
  const rel = path.relative(SRC, abs);
  if (rel.startsWith('..') || path.isAbsolute(rel)) return null;
  return rel.split(path.sep).join('/');
}

/** src 기준 경로의 영역: { area: 'domains'|'shared'|'app'|기타, domain } */
function areaOf(rel) {
  const [top, second] = rel.split('/');
  return { area: top, domain: top === 'domains' ? second : undefined };
}

const domainBoundary = {
  meta: {
    type: 'problem',
    docs: { description: '상대 경로로 다른 화면 도메인·app에 들어가지 않는다(S01 §4)' },
    schema: [],
    messages: {
      otherDomain: "다른 도메인 '{{target}}'은 '@/domains/{{target}}'(공개면 index.ts)로만 import한다.",
      sharedUp: "shared는 domains·app을 import하지 않는다('{{spec}}').",
    },
  },
  create(context) {
    const fileRel = srcRel(path.resolve(context.filename));
    if (!fileRel) return {};
    const from = areaOf(fileRel);
    function check(node) {
      const spec = node.source && node.source.value;
      if (typeof spec !== 'string' || !spec.startsWith('.')) return; // 별칭·패키지는 no-restricted-imports 담당
      const targetRel = srcRel(path.resolve(path.dirname(path.resolve(context.filename)), spec));
      if (!targetRel) return;
      const to = areaOf(targetRel);
      if (from.area === 'shared' && (to.area === 'domains' || to.area === 'app')) {
        context.report({ node: node.source, messageId: 'sharedUp', data: { spec } });
      } else if (to.area === 'domains' && to.domain && to.domain !== from.domain) {
        context.report({ node: node.source, messageId: 'otherDomain', data: { target: to.domain } });
      }
    }
    return { ImportDeclaration: check, ExportNamedDeclaration: check, ExportAllDeclaration: check };
  },
};

export default tseslint.config(
  { ignores: ['dist', 'node_modules'] },
  {
    files: ['**/*.{ts,tsx,js}'],
    extends: [js.configs.recommended, ...tseslint.configs.recommended],
    languageOptions: { ecmaVersion: 2023, globals: { ...globals.browser, ...globals.node } },
    plugins: { 'react-hooks': reactHooks, pharmmes: { rules: { 'domain-boundary': domainBoundary } } },
    rules: {
      ...reactHooks.configs.recommended.rules,
      'pharmmes/domain-boundary': 'error',
      'no-restricted-imports': ['error', {
        patterns: [{ group: ['@/domains/*/**'], message: "다른 도메인은 '@/domains/<도메인>'(공개면 index.ts)로만 import한다." }],
      }],
    },
  },
  {
    files: ['src/shared/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': ['error', {
        patterns: [
          { group: ['@/domains', '@/domains/**', '@/app', '@/app/**'], message: 'shared는 domains·app을 import하지 않는다(도메인 지식 없는 공용 부품).' },
        ],
      }],
    },
  },
);
