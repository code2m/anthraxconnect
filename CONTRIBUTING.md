# Contributing to AnthraxConnect

Thanks for taking the time to contribute. Bug reports, documentation fixes, translations and
focused pull requests are all welcome.

## Before you start

- **Bugs:** open an issue with the version, reproduction steps and relevant logs. Remove
  secrets, tokens and customer data first.
- **Features:** open an issue and describe the problem before writing code. Large changes that
  arrive without discussion are hard to review and may be declined.
- **Security:** never open a public issue for a vulnerability. Follow [SECURITY.md](SECURITY.md).

## Development setup

Follow the [quick start](README.md) and [frontend guide](frontend/README.md). You need the Go
version from `go.mod`, Node.js 24 and the pnpm version pinned in `frontend/package.json`.

```sh
corepack enable
cd frontend && pnpm install --frozen-lockfile && cd ..
make run-backend
make run-frontend-main
```

For plain-HTTP local development set `app.server.disable_secure_cookies = true` in
`config.toml`. Never ship that setting for a public HTTPS deployment.

To exercise the container image locally, build a Linux binary first — a binary built for your
workstation will not run inside Alpine:

```sh
make build-linux
docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build
```

## Code style

- Go: `gofmt` (and `go vet`) on every touched file. Keep packages small and follow the
  existing `internal/<domain>` structure.
- Vue/JS: match the surrounding code, use the shared components and theme tokens from
  `shared-ui/`, and keep the Vitest suite green. The ESLint config is available with
  `pnpm lint` in `frontend/`; run it on the files you touch rather than the whole tree.
- Database: changes go through a new file in `internal/migrations/` plus the matching
  `schema.sql` update. Never rewrite a migration that has shipped.
- User-facing strings: add them to `i18n/en-US.json` with translation keys and keep
  interpolation placeholders intact. Other locales can follow in separate pull requests.

## Tests

Run the suites that cover your change before opening a pull request:

```sh
make test-db      # throwaway PostgreSQL for integration tests
make test         # Go + frontend unit tests
make test-db-down
```

- Go integration tests skip automatically when no database is reachable; set
  `ANTHRAXCONNECT_TEST_DB_DSN` to point them at your own instance.
- Frontend unit tests: `cd frontend && pnpm test:run`.
- Cypress end-to-end tests need a running backend and test services:
  `cd frontend && pnpm test:e2e:ci`.

## Pull requests

- Keep one concern per pull request and link the issue it resolves.
- Describe the problem, the resulting behaviour and how you validated it.
- Include screenshots or a short recording for UI changes.
- Make sure CI is green. The workflows run the same commands listed above.

## License of contributions

AnthraxConnect is licensed under the [GNU Affero General Public License v3.0](LICENSE). By
submitting a contribution you agree to license it under the same terms. Do not paste code from
projects with incompatible licenses.
