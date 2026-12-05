# AnthraxConnect security

Report vulnerabilities privately through the Security tab of this GitHub repository using
**Report a vulnerability**, when private vulnerability reporting is enabled. If that option
is unavailable, open an issue requesting a private reporting channel without including
vulnerability details, credentials, or exploit code. Maintainers must configure this channel
before the public release.

Include the affected version, reproduction steps, impact, and any proposed fix. Verify findings
before submitting a report and keep sensitive details private until coordinated disclosure.

## Threat model

AnthraxConnect is **self-hosted and single-tenant**. Agents and admins are trusted internal staff. The only untrusted surfaces are the **livechat widget** (anonymous contacts) and **inbound email**.

The permission system is a policy layer over already-trusted users, not a boundary between mutually distrusting parties. Admin permissions (`*:manage`, `*:read_all`) grant full control over their scope and are not granted by default.

## Out of scope

- An admin exercising a documented admin capability (configuring webhooks, OIDC providers, automations, templates, inboxes, etc.). It is up to the operator to grant these capabilities only to trusted users. Defects in the admin code paths (SQLi, RCE, auth bypass, etc.) remain in scope.
- SSRF via admin-configured outbound URLs (webhooks, OIDC provider discovery, AI provider and custom tool calls, etc.). In single-tenant self-hosted deployments the admin already controls the host, so this is not a privilege boundary. Deployments where these URLs come from untrusted parties (e.g. multi-tenant/hosted) can enable the `[ssrf]` guard in the config to block requests to private/reserved IP ranges. See `[ssrf]` in `config.sample.toml`.

Anything else is in scope.
