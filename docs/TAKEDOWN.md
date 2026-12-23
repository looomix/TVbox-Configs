# Takedown and Compliance

This project is a **configuration text generator**. It does not host, store, cache, transcode
or proxy any audio/video content. It only arranges public third-party API addresses and
category labels into JSON/TXT files.

## Submitting a takedown request

Use the repository issue template **Content / copyright removal request**. Please provide:

1. The exact API URL, source name or file path to remove or block.
2. The rights basis or platform policy basis, with publicly verifiable evidence.
3. Contact details for follow-up (optional).

## Handling process

- **Acknowledge**: within 3 business days.
- **Review**: verify the notice and locate the endpoint in `sources/overrides.json` or
  `sources/sources.json`.
- **Action**: add the normalized endpoint to `blocked` in `sources/overrides.json` and
  regenerate; the entry is removed from every published config and cannot be re-added by
  feeds (`removed` tombstone).
- **Notify**: reply to the issue once the removal is published.
- **Repeat notices**: abusive or knowingly false notices may be closed without action.

## Age-restricted content

- 18+ and adult content are isolated in `api/18plus/` and `api/adult/`, never mixed with each
  other or general configs.
- Each restricted directory contains an age-gate `README.md`.
- README does not list restricted subscription links.
- Users are responsible for compliance with the laws of their jurisdiction.

## Security disclosure

Do not report exploitable security issues in public issues. Use GitHub **Security → Report a
vulnerability**. See [Security Policy](../SECURITY.md).