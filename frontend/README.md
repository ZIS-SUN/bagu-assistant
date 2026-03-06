# Vue 3 + TypeScript + Vite

This template should help get you started developing with Vue 3 and TypeScript in Vite. The template uses Vue 3 `<script setup>` SFCs, check out the [script setup docs](https://v3.vuejs.org/api/sfc-script-setup.html#sfc-script-setup) to learn more.

Learn more about the recommended Project Setup and IDE Support in the [Vue Docs TypeScript Guide](https://vuejs.org/guide/typescript/overview.html#project-setup).

## Build scripts

- `npm run typecheck`: run TypeScript checks only.
- `npm run build:bundle`: bundle with Vite only.
- `npm run build`: typecheck + bundle (CI/default flow).
- `npm run build:analyze`: bundle in `analyze` mode with sourcemap output for chunk inspection.

## Bundle strategy

- Vendor chunks are split by domain (`vue`, `element-plus`, `echarts`, `markdown`, `http-audio`) to reduce large mixed bundles.
- `echarts` and `zrender` are isolated into chart-related vendor chunks to avoid pulling chart runtime into generic bundles.
- Dev proxy target can be overridden by `VITE_API_PROXY_TARGET` (default: `http://localhost:8080`).
- API 鉴权头通过 `VITE_API_KEY` 注入，请与后端 `APP_API_KEY` 保持一致。
