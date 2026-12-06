# Security policy

## Reporting a vulnerability

Report vulnerabilities privately through the **Security** tab of this repository using
**Report a vulnerability** (GitHub private vulnerability reporting). Do not open a public
issue, and do not include exploit details, credentials or customer data in public channels.

Please include:

- the affected version or commit;
- reproduction steps and preconditions;
- impact and affected component;
- any proposed fix or mitigation.

You can expect an initial response within a few working days. We will confirm the issue,
prepare a fix and coordinate disclosure with you, crediting you in the release notes unless
you prefer otherwise. Please give us a reasonable window before public disclosure.

## Supported versions

Security fixes are provided for the latest release on the `main` branch. Older releases are
not maintained; upgrade before reporting if you can reproduce on the current version.

## Threat model

AnthraxConnect is **self-hosted and single-tenant**. Agents and admins are trusted internal
staff. The only untrusted surfaces are the **live-chat widget** (anonymous contacts) and
**inbound email**.

The permission system is a policy layer over already-trusted users, not a boundary between
mutually distrusting parties. Admin permissions (`*:manage`, `*:read_all`) grant full control
over their scope and are not granted by default.

## Out of scope

- An admin exercising a documented admin capability (configuring webhooks, OIDC providers,
  automations, templates, inboxes, and so on). Operators must grant these capabilities only to
  trusted users. Defects in admin code paths (SQL injection, RCE, auth bypass) remain in scope.
- SSRF via admin-configured outbound URLs (webhooks, OIDC discovery, AI providers, custom
  tools). In single-tenant deployments the admin already controls the host, so this is not a
  privilege boundary. Hosted or multi-tenant deployments can enable the `[ssrf]` guard in
  `config.sample.toml` to block private and reserved address ranges.
- Missing hardening that depends on deployment choices (TLS, reverse-proxy headers, database
  access control, OS-level permissions) unless the documentation recommends an insecure setup.

Anything else is in scope.
