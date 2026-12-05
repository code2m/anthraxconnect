# AnthraxConnect

Open-source, self-hosted customer support software for email, live chat, and WhatsApp.
AnthraxConnect combines a Go backend with a Vue 3 interface and runs as a single application
binary backed by PostgreSQL and Redis.

## Features

- Shared inbox for email, live chat, and WhatsApp through the Meta Cloud API.
- Teams, tags, custom statuses and attributes, snoozing, and conversation search.
- Multilingual help center, AI assistant, and T-Rax agent copilot.
- Automation rules, macros, automatic assignment, and SLA management.
- Customer satisfaction surveys, analytics, and activity logs.
- Role-based permissions, OpenID Connect sign-in, API access, and webhooks.

## Requirements

- Go: the version specified in [go.mod](go.mod).
- Node.js: version 24 for parity with CI; minimum version is in [frontend/package.json](frontend/package.json).
- pnpm: the version pinned in `frontend/package.json`, available through Corepack.
- PostgreSQL 17 and Redis 7.
- Docker Compose for the container setup below.

## Build and run with Docker

Run these commands from the repository root. Build the binary and embedded assets before
building the image; the Dockerfile packages the compiled application.

```sh
corepack enable
make build
cp config.sample.toml config.toml
mkdir -p uploads
```

Edit `config.toml` before starting the services. Set `app.encryption_key` to a unique random
32-character value and keep it stable. Configure database credentials consistently in the
config and Compose environment. Set `LIBREDESK_SYSTEM_USER_PASSWORD` to a strong initial
password in your shell environment.

```sh
docker compose up -d --build
```

The application installs or upgrades its database on startup. Visit `http://localhost:9000`
and sign in as `System` with the initial password. Use HTTPS through a reverse proxy for
public deployments; secure cookies are enabled by default. Configure the application root
URL and email delivery for your installation.

To set or reset the System password interactively:

```sh
docker compose exec app ./libredesk --set-system-user-password
```

## Development and testing

The executable is named `libredesk`; environment variables, Go import paths, and integration
identifiers retain their existing names for compatibility.

```sh
make run-backend
# In another terminal:
make run-frontend-main
```

For local development, configure PostgreSQL and Redis in `config.toml` for the endpoints
reachable from your shell. For local HTTP development, set `app.server.disable_secure_cookies = true`. Keep secure
cookies enabled for public HTTPS installations.

```sh
make test-db
make test
make test-db-down
```

Database tests skip when their test database is unavailable. Use an isolated test database;
`LIBREDESK_TEST_DB_DSN` overrides the default test connection. See the [frontend guide](frontend/README.md)
for frontend builds and end-to-end testing, and [CONTRIBUTING.md](CONTRIBUTING.md) to contribute.

## Security

See [SECURITY.md](SECURITY.md) for private vulnerability reporting and the deployment threat model.

## License and acknowledgements

AnthraxConnect is maintained by AnthraxConnect and is derived from
[LibreDesk](https://github.com/abhinavxd/libredesk). It retains the
[GNU Affero General Public License v3.0](LICENSE) and the original authors' notices.
