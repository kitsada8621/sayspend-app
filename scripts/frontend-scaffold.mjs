// Scaffolds the frontend described in frontend/CLAUDE.md.
// Run scripts\scaffold.cmd (Windows) or `node scripts/scaffold.mjs` (Linux/macOS/WSL).
// Existing files are never overwritten.
import { execSync } from 'node:child_process';
import { existsSync, mkdirSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');

const json = (value) => `${JSON.stringify(value, null, 2)}\n`;

// Versions are exact on purpose (pinned dependencies).
// TypeScript stays on 6.0: typescript-eslint does not support 7 yet.
const packageJson = {
  name: 'sayspend-frontend',
  private: true,
  version: '0.0.0',
  type: 'module',
  engines: { node: '>=24' },
  scripts: {
    dev: 'vite',
    lint: 'eslint .',
    test: 'vitest run',
    build: 'tsc --noEmit && vite build',
    preview: 'vite preview',
  },
  dependencies: {
    '@emotion/react': '11.14.0',
    '@emotion/styled': '11.14.1',
    '@mui/material': '9.6.0',
    '@tanstack/react-query': '5.108.7',
    echarts: '6.1.0',
    i18next: '27.2.12',
    'i18next-browser-languagedetector': '8.3.1',
    'lucide-react': '1.91.0',
    react: '19.3.1',
    'react-dom': '19.3.1',
    'react-i18next': '18.0.3',
    'react-router': '8.5.4',
  },
  devDependencies: {
    '@eslint/js': '10.0.1',
    '@types/node': '24',
    '@types/react': '19',
    '@types/react-dom': '19',
    '@vitejs/plugin-react': '6.3.1',
    eslint: '10.17.0',
    'eslint-plugin-react-hooks': '7.1.1',
    globals: '17',
    typescript: '6.0',
    'typescript-eslint': '8.75.0',
    vite: '8.4.2',
    'vite-plugin-pwa': '2.0.0',
    vitest: '5.1.2',
  },
};

const tsconfig = {
  compilerOptions: {
    target: 'ES2023',
    lib: ['ES2023', 'DOM', 'DOM.Iterable'],
    module: 'ESNext',
    moduleResolution: 'bundler',
    jsx: 'react-jsx',
    types: ['vite/client', 'vite-plugin-pwa/client', 'node'],
    strict: true,
    noEmit: true,
    isolatedModules: true,
    verbatimModuleSyntax: true,
    resolveJsonModule: true,
    skipLibCheck: true,
    noUnusedLocals: true,
    noUnusedParameters: true,
    noFallthroughCasesInSwitch: true,
  },
  include: ['src', 'vite.config.ts'],
};

const files = {
  'package.json': json(packageJson),
  'tsconfig.json': json(tsconfig),

  'vite.config.ts': `import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';
import { VitePWA } from 'vite-plugin-pwa';

export default defineConfig({
  plugins: [
    react(),
    // Precaches static build assets only; API responses are never cached.
    VitePWA({
      registerType: 'autoUpdate',
      manifest: { name: 'SaySpend', short_name: 'SaySpend', display: 'standalone' },
      workbox: { navigateFallbackDenylist: [/^\\/api\\//] },
    }),
  ],
});
`,

  'eslint.config.js': `import js from '@eslint/js';
import reactHooks from 'eslint-plugin-react-hooks';
import { defineConfig, globalIgnores } from 'eslint/config';
import globals from 'globals';
import tseslint from 'typescript-eslint';

export default defineConfig(
  globalIgnores(['dist', 'dev-dist', 'coverage']),
  { files: ['scripts/**/*.mjs'], extends: [js.configs.recommended], languageOptions: { globals: globals.node } },
  {
    files: ['**/*.{ts,tsx}'],
    extends: [js.configs.recommended, tseslint.configs.recommended, reactHooks.configs.flat.recommended],
    languageOptions: { globals: globals.browser },
    rules: { '@typescript-eslint/no-explicit-any': 'error' },
  },
  {
    files: ['src/{pages,components}/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': ['error', { patterns: [{ group: ['**/api', '**/api/**'], message: 'pages and components must not import api directly.' }] }],
    },
  },
);
`,

  'index.html': `<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>SaySpend</title>
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/app/main.tsx"></script>
  </body>
</html>
`,

  'src/app/main.tsx': `import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { registerSW } from 'virtual:pwa-register';
import { App } from './App';
import './i18n';

registerSW({ immediate: true });

const container = document.getElementById('root');
if (!container) throw new Error('Missing #root element');

createRoot(container).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
`,

  'src/app/App.tsx': `import CssBaseline from '@mui/material/CssBaseline';
import { ThemeProvider } from '@mui/material/styles';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider } from 'react-router/dom';
import { ErrorBoundary } from '../components/ErrorBoundary';
import { router } from './router';
import { theme } from './theme';

const queryClient = new QueryClient();

export function App() {
  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <ErrorBoundary>
        <QueryClientProvider client={queryClient}>
          <RouterProvider router={router} />
        </QueryClientProvider>
      </ErrorBoundary>
    </ThemeProvider>
  );
}
`,

  'src/app/theme.ts': `import { createTheme } from '@mui/material/styles';

// The default mode follows the OS; MUI persists a user override.
export const theme = createTheme({
  colorSchemes: { light: true, dark: true },
});
`,

  'src/app/router.tsx': `import { createBrowserRouter } from 'react-router';

export const router = createBrowserRouter([
  { path: '/', lazy: async () => ({ Component: (await import('../pages/ChatPage')).ChatPage }) },
]);
`,

  'src/app/i18n.ts': `import i18n from 'i18next';
import LanguageDetector from 'i18next-browser-languagedetector';
import { initReactI18next } from 'react-i18next';
import enCommon from '../locales/en/common.json';
import thCommon from '../locales/th/common.json';

i18n.on('languageChanged', (language) => {
  document.documentElement.lang = language;
});

void i18n
  .use(LanguageDetector)
  .use(initReactI18next)
  .init({
    resources: { en: { common: enCommon }, th: { common: thCommon } },
    supportedLngs: ['th', 'en'],
    nonExplicitSupportedLngs: true,
    load: 'languageOnly',
    fallbackLng: 'en',
    defaultNS: 'common',
    detection: { order: ['localStorage', 'navigator'], caches: ['localStorage'] },
    interpolation: { escapeValue: false },
  });
`,

  'src/app/i18n.test.ts': `import { describe, expect, it } from 'vitest';

const modules = import.meta.glob<Record<string, unknown>>('../locales/*/*.json', { eager: true, import: 'default' });

function keysOf(value: unknown, prefix: string): string[] {
  if (typeof value !== 'object' || value === null) return [prefix];
  return Object.entries(value).flatMap(([key, child]) => keysOf(child, \`\${prefix}.\${key}\`));
}

function keysFor(language: string): string[] {
  return Object.entries(modules)
    .filter(([path]) => path.includes(\`/\${language}/\`))
    .flatMap(([path, content]) => keysOf(content, path.slice(path.lastIndexOf('/') + 1)))
    .sort();
}

describe('locales', () => {
  it('th and en have identical key sets', () => {
    expect(keysFor('th')).not.toHaveLength(0);
    expect(keysFor('th')).toEqual(keysFor('en'));
  });
});
`,

  'src/components/ErrorBoundary.tsx': `import Alert from '@mui/material/Alert';
import { Component, type ReactNode } from 'react';
import { Translation } from 'react-i18next';

interface Props {
  children: ReactNode;
}

interface State {
  hasError: boolean;
}

// Error boundaries are the one case React only supports as a class.
export class ErrorBoundary extends Component<Props, State> {
  state: State = { hasError: false };

  static getDerivedStateFromError(): State {
    return { hasError: true };
  }

  render() {
    if (!this.state.hasError) return this.props.children;
    return <Translation>{(t) => <Alert severity="error">{t('common:error.unexpected')}</Alert>}</Translation>;
  }
}
`,

  'src/pages/ChatPage.tsx': `import Container from '@mui/material/Container';
import Typography from '@mui/material/Typography';
import { useTranslation } from 'react-i18next';

export function ChatPage() {
  const { t } = useTranslation();
  return (
    <Container component="main">
      <Typography variant="h4" component="h1">
        {t('common:app.name')}
      </Typography>
    </Container>
  );
}
`,

  'src/locales/th/common.json': json({ app: { name: 'SaySpend' }, error: { unexpected: 'เกิดข้อผิดพลาดที่ไม่คาดคิด' } }),
  'src/locales/en/common.json': json({ app: { name: 'SaySpend' }, error: { unexpected: 'Something went wrong' } }),

  'src/types/api.ts': `export interface ApiFieldError {
  field: string;
  message: string;
}

export interface PageMeta {
  page: number;
  pageSize: number;
  [key: string]: unknown;
}

export interface ApiResponse<T> {
  status: number;
  code: string;
  message: string;
  data?: T;
  meta?: PageMeta;
  errors?: ApiFieldError[];
  traceId: string;
}
`,

  // Layers with no code yet; .gitkeep keeps them in git.
  'src/hooks/.gitkeep': '',
  'src/services/.gitkeep': '',
  'src/api/.gitkeep': '',
  'src/utils/.gitkeep': '',
};

for (const [path, content] of Object.entries(files)) {
  const target = join(root, path);
  if (existsSync(target)) {
    console.log(`skip    ${path}`);
    continue;
  }
  mkdirSync(dirname(target), { recursive: true });
  writeFileSync(target, content);
  console.log(`create  ${path}`);
}

console.log('\nInstalling dependencies...');
execSync('npm install', { cwd: root, stdio: 'inherit' });
