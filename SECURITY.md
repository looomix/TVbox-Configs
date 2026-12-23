# Security Policy

## Scope

This policy covers the source under `cmd/` and `internal/`, GitHub Actions workflows, scripts
and generated configuration text. Security issues in third-party sites themselves should be
reported directly to those sites.

## Reporting a vulnerability

Use **Security → Report a vulnerability** (Private Vulnerability Reporting) in this repository.
Please do not open a public issue. Include:

- affected version / commit and reproduction steps;
- impact description (for example SSRF bypass, command injection, supply-chain risk);
- a minimal fix suggestion if possible.

Maintainers will acknowledge as soon as possible and credit reporters after a fix is released
(if desired).

## Built-in protections

- **SSRF protection** — `internal/safehttp` resolves DNS at dial time and rejects loopback, private, CGNAT, link-local, multicast and unspecified addresses (including `169.254.169.254`). Every redirect hop is re-validated; only `http`/`https` are allowed. Only tests opt into loopback.
- **Resource limits** — upstream feed/live responses are capped at 4 MiB / 2 MiB; probe responses at 2 MiB; at most 5 redirects; playback samples are range-limited and time-boxed.
- **Input sanitisation** — Spider/plugin entries (type 3/4, `csp_`, jar) are dropped at parse time; names are stripped of control characters and separators before publishing; alias counts are bounded; 18+/adult directories carry age-gate notices and stay isolated from general configs.
- **Least privilege** — workflows default to read-only permissions (the update workflow only requests `contents: write`); no PAT is persisted; all published URLs are public and credential-free. Third-party actions are pinned to commit SHAs.
- **Supply chain** — zero third-party Go dependencies; Dependabot, CI gates (`vet`, `staticcheck`, `govulncheck`, race tests, schema validation) and SHA-256 release checksums are enabled.
- **Takedown and compliance** — see [Takedown](TAKEDOWN.md); reports are handled privately through the takedown issue template.

## Out of scope

- legality, availability and regional restrictions of third-party video sources;
- risks introduced by local changes to `sources/overrides.json` or forks;
- intermediate links when accessing public files through unofficial mirrors (gh-proxy / jsDelivr).