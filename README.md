# AnthraxConnect

[![Go](https://github.com/code2m/anthraxconnect/actions/workflows/go.yml/badge.svg)](https://github.com/code2m/anthraxconnect/actions/workflows/go.yml)
[![Frontend CI](https://github.com/code2m/anthraxconnect/actions/workflows/frontend-ci.yml/badge.svg)](https://github.com/code2m/anthraxconnect/actions/workflows/frontend-ci.yml)
[![License: AGPL-3.0](https://img.shields.io/badge/license-AGPL--3.0-blue.svg)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/code2m/anthraxconnect)](go.mod)

AnthraxConnect is an open-source, self-hosted customer support platform for email, live chat
and WhatsApp. It runs as a single Go binary with an embedded Vue 3 interface, backed by
PostgreSQL and Redis. There are no per-seat fees, no hosted dependency and no vendor lock-in:
you run it on your own infrastructure and own the data.

## Why AnthraxConnect

- **One inbox for every channel.** Email, an embeddable live-chat widget and WhatsApp
  (Meta Cloud API) land in the same shared inbox with a single conversation view.
- **Built for support teams.** Teams, tags, custom statuses and attributes, snoozing, saved
  views, internal notes and full-text search.
- **Automation that removes busywork.** Rules, macros, round-robin assignment, business hours
  and SLA policies with breach tracking.
- **AI where it helps.** A help-center assistant for customers and T-Rax, an agent copilot that
  summarises conversations and drafts replies. Any OpenAI-compatible provider can be used.
- **Multilingual help center.** Collections, articles and search in the languages you publish.
- **Operational visibility.** CSAT surveys, reporting, activity logs and webhooks.
- **Enterprise plumbing without the enterprise contract.** Role-based permissions, OpenID
  Connect sign-in, API access and audit-friendly activity history.

## Architecture

```
                    ┌──────────────────────────────┐
 Email (IMAP/SMTP)  │                              │
 Live chat (WS)     │        anthraxconnect        │      PostgreSQL 17
 WhatsApp (Cloud) ──┼──►  Go + fasthttp + Vue 3  ──┼──►   Redis 7
 Webhooks / API     │     (single binary, embedded │
                    │      static assets)          │
                    └──────────────────────────────┘
```

| Component | Responsibility |
| --- | --- |
| `cmd/` | HTTP server, routes, handlers, CLI flags and startup install/upgrade |
| `internal/` | Domain packages: conversations, inboxes, channels, users, SLAs, automation, AI, reports, search |
| `frontend/apps/main` | Agent and admin dashboard (Vue 3, Vite, Tailwind) |
| `frontend/apps/widget` | Embeddable live-chat widget |
| `shared-ui/` | Shared Vue components, theme tokens and Tailwind config |
| `schema.sql` | Database schema applied on install, with versioned migrations in `internal/migrations` |
| `static/` | Embedded assets: email templates, help-center themes, widget loader |

The frontend is compiled into the binary at build time, so a deployment is one executable, a
database and Redis.

## Quick start with Docker

Requirements: Docker with Compose, and — to build the binary — Go (see `go.mod`), Node.js 24
and pnpm.

```sh
corepack enable
make build                     # builds the frontend and the anthraxconnect binary
cp config.sample.toml config.toml
mkdir -p uploads
```

Edit `config.toml` before starting the services:

- set `app.encryption_key` to a unique 32-character value (`openssl rand -hex 16`) and keep it;
- set `[db]` credentials and keep them in sync with the Compose environment;
- set the root URL and `[smtp]`/`[imap]` settings for your mail provider.

```sh
export ANTHRAXCONNECT_SYSTEM_USER_PASSWORD='a-strong-initial-password'
export POSTGRES_PASSWORD='a-strong-database-password'
docker compose up -d --build
```

Open `http://localhost:9000` and sign in as `System` with the password you exported. The
application installs or upgrades the schema on startup.

To change the System password later:

```sh
docker compose exec app ./anthraxconnect --set-system-user-password
```

Put the application behind an HTTPS reverse proxy before exposing it to real traffic; session
cookies are secure by default. Set `app.root_url` to the public URL so links in emails and the
help center are correct.

### Configuration

`config.sample.toml` documents every setting. Two ways to configure the app:

- `config.toml` — the file mounted into the container;
- environment variables prefixed with `ANTHRAXCONNECT_`, using `__` for nesting, for example
  `ANTHRAXCONNECT_DB__PASSWORD` or `ANTHRAXCONNECT_APP__SERVER__ADDRESS`.

Environment variables override the file. Keep secrets out of version control: `config.toml`
and `.env` are ignored by git.

## Development

```sh
make run-backend          # Go API on :9000
make run-frontend-main    # dashboard with hot reload
make run-frontend-widget  # widget with hot reload
```

The frontend proxies `/api` and WebSocket traffic to `http://127.0.0.1:9000`. Override the
targets with `LD_API_TARGET` and `LD_WS_TARGET`, and the ports with `LD_DEV_PORT` and
`LD_WIDGET_DEV_PORT`. For plain-HTTP local development set
`app.server.disable_secure_cookies = true`; keep it enabled for HTTPS deployments.

### Tests

```sh
make test-db   # throwaway PostgreSQL on 127.0.0.1:5433
make test      # Go tests + frontend unit tests
make test-db-down
```

Go integration tests need a database and are skipped when none is reachable. Point them at
your own with `ANTHRAXCONNECT_TEST_DB_DSN`. Frontend-only runs:

```sh
cd frontend
pnpm test:run
pnpm test:e2e:ci   # Cypress end to end, needs a running backend on :9000
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the full development workflow.

## Upgrades and backups

The application applies pending schema migrations at startup (`--upgrade`), then serves
traffic. Before upgrading:

1. back up PostgreSQL (`pg_dump`) and the `uploads/` directory;
2. pull the new image or rebuild from the new source;
3. start the container and confirm the migrations logged without errors.

Redis holds transient state (sessions, rate-limit counters, queues) and can be flushed during
maintenance without losing conversation data.

## Security

Please report vulnerabilities privately — see [SECURITY.md](SECURITY.md). The threat model
assumes self-hosted, single-tenant use with trusted staff accounts; the only untrusted
surfaces are the public live-chat widget and inbound email.

## Relationship to LibreDesk

AnthraxConnect is an independent, self-hosted support platform derived from
[LibreDesk](https://github.com/abhinavxd/libredesk), an excellent AGPL-licensed project.
AnthraxConnect keeps that license and the original authors' notices, and adds its own
channels, branding, packaging and operational changes. See [NOTICE](NOTICE) for attribution
and [CHANGELOG.md](CHANGELOG.md) for what changed.

## License

[GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0). This is an OSI-approved free
software license: you may use, study, modify and redistribute the software, including
commercially, provided you keep the same license and offer the corresponding source to users
who interact with it over a network.

If you run a modified AnthraxConnect as a public service, the AGPL requires that you make the
source of that modified version available to its users. Running an unmodified release does not
create that obligation.
