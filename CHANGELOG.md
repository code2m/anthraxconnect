# Changelog

All notable changes to AnthraxConnect are documented here. This project follows
[Semantic Versioning](https://semver.org/).

## v1.0.0 — 2026-12-05

First public AnthraxConnect release. Derived from AnthraxConnect upstream through commit
`486ab14b`, with the following changes:

### Added

- Docker image, Compose stack and release pipeline build under the AnthraxConnect name,
  publishing to `ghcr.io`.
- Update checks now read this repository's GitHub releases instead of an upstream feed.
- `NOTICE`, `CODE_OF_CONDUCT.md`, pull-request template, dependency updates and this
  changelog.
- Architecture, configuration, upgrade and backup documentation.

### Changed

- Product name, binary (`anthraxconnect`), environment prefix (`ANTHRAXCONNECT_`),
  session cookie, Redis stream names, database defaults and container paths.
- Live-chat widget identifiers, storage keys and identity headers use the
  `AnthraxConnect` naming.
- Container metadata sets `org.opencontainers.image.vendor=AnthraxConnect`.
- The AI copilot is called T-Rax.
- The inbox conversation list shows the reference number.

### Removed

- AnthraxConnect-specific public documentation, branding instructions and the Docker Hub release
  target.

### Known limitations

- Split and merge of conversations are not implemented yet.
- The admin dashboard has no screenshots in this repository yet.

Upstream AnthraxConnect features (shared inbox, help center, automation, SLAs, reports, AI
assistance) are included and documented in the README.
