import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import { wgslVitePlugin } from '@vgpu/wgsl/loader-vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        // k6 scripts run in k6's own runtime, whose modules the type checker cannot see.
        // .claude/skills is third-party skill code, kept as installed.
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**', 'loadtest/k6/**', '.claude/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        // evidence/ keeps raw test output as it was produced.
        ignorePatterns: [
            '**/*.md',
            'resources/views/**',
            '.claude/**',
            'ai-sessions/**',
            'graphify-out/**',
            'evidence/**',
        ],
        overrides: [{ files: ['*.yaml', '*.yml'], options: { tabWidth: 2 } }],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
        wgslVitePlugin(),
    ]),
    server: {
        host: process.env.VITE_HOST ?? 'localhost',
        hmr: { host: 'localhost' },
        watch: { ignored: ['**/storage/**'] },
    },
});
