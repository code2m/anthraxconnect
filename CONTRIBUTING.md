# Contributing to AnthraxConnect

Open an issue in this repository for a bug or feature proposal. Discuss substantial changes
before implementing them and keep each pull request focused on one concern.

## Development

Follow the [setup instructions](README.md) and [frontend guide](frontend/README.md).
Use the Go version in `go.mod` and the pnpm version pinned in `frontend/package.json`.
Follow the existing code style and run `gofmt` on modified Go files.

## Pull requests

Describe the problem, resulting behavior, and relevant validation. Run the tests appropriate
to the change; `make test` runs the Go and frontend unit suites. Database integration tests
need a dedicated PostgreSQL instance, and Cypress needs a running application and test services.
The CI workflow documents the complete end-to-end environment.

For translations, submit focused changes to the files in `i18n/`, preserving translation keys
and interpolation placeholders. Include the corresponding English string for new messages.

Report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).
Contributions are distributed under the repository's [AGPL-3.0 license](LICENSE).
