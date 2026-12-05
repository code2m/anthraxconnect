# AnthraxConnect frontend

The Vue 3 frontend contains the main application, live-chat widget, and shared UI components.
Run the commands below from `frontend`. Use the Node.js requirements and pnpm version in
[package.json](package.json).

## Setup and development

```sh
corepack pnpm install --frozen-lockfile
corepack pnpm dev:main
# Or run the widget development server:
corepack pnpm dev:widget
```

The backend defaults to `http://127.0.0.1:9000`. Override the proxy with `LD_API_TARGET` and
`LD_WS_TARGET`; `LD_DEV_PORT` and `LD_WIDGET_DEV_PORT` override the development ports.
See the [repository README](../README.md) for backend and database setup.

## Production builds

```sh
corepack pnpm build:main
corepack pnpm build:widget
corepack pnpm build:widget-loader
```

Build output is written to `dist/main`, `dist/widget`, and `../static/widget.min.js`.
Use `make build` from the repository root to build and embed all application assets.

## Tests

```sh
corepack pnpm test:run
```

Cypress end-to-end tests target a running backend at `http://localhost:9000`:

```sh
corepack pnpm test:e2e:ci
```

Use an isolated test installation. The complete setup, including PostgreSQL, Redis, MailHog,
System credentials, and the mock WhatsApp API, is in
[the CI workflow](../.github/workflows/frontend-ci.yml).

## Formatting

```sh
corepack pnpm lint
```

The lint command applies fixes to files; review the resulting changes before committing.
