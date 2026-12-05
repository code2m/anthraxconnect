# Roadmap

AnthraxConnect is at its first public release. Priorities, in order:

## Near term

- Split and merge conversations, with an activity-log entry recording who moved which
  messages and which tickets were affected.
- Screenshots and a short guided tour in the README and docs.
- Published API reference generated from the route table.
- Helm chart and a hardened production Compose example (TLS termination, backups, health
  checks).

## Next

- Conversation search improvements for large mailboxes (ranking, filters, saved searches).
- Additional channels: Telegram and SMS gateways.
- Fine-grained audit exports for compliance reviews.
- More complete translations; the UI falls back to English for missing keys.

## How items get prioritised

Issues with clear reproduction steps and a described use case move first. If you need a
feature for a deployment, open an issue describing the workflow it unblocks — that carries
more weight than a vote count.

Delivered items are announced in [CHANGELOG.md](CHANGELOG.md) and released as tagged versions.
