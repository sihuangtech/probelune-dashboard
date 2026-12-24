# Changelog

[简体中文](CHANGELOG.zh-CN.md)

Notable changes, grouped by version. Dates are release dates (UTC+8). Downloads and validation notes are on [GitHub Releases](https://github.com/sihuangtech/probelune-dashboard/releases).

## [0.2.0] - 2026-12-25

### Added

- Tide panel on the overview: the water level shows the share of healthy monitors, and failing monitors are listed on it.

### Changed

- Overview results are shown in a table that compares every probe location, and it adapts to phone screens.
- Larger text, stronger contrast and more consistent status colors in the light and dark themes.
- Redesigned sign-in page and a simpler top bar. History charts now follow the theme.
- Container web build uses Node.js 26.15.0 (previously 26.13.1).
- Container server build uses Go 1.27.5 (previously 1.27.3).
- Container runtime uses Alpine 3.25.1 (previously 3.24.4).
- Web dependencies updated, including Vue 3.5.48, Element Plus 2.14.10, Vue Router 5.7.7, Vue I18n 11.6.0 and Vite 8.4.6.
- Server modules updated, including `golang.org/x/crypto` 0.62.0, `golang.org/x/oauth2` 0.38.0 and `modernc.org/sqlite` 1.64.0.

### Fixed

- Open incidents are now closed when their monitor is archived or paused, or their node is disabled or revoked. The timeline records the reason, and no recovery notification is sent.

### Security

- Web dependency updates resolve every advisory reported by `npm audit`, including a critical one in the Vite development server.

## [0.1.2] - 2026-11-24

### Added

- Optional read-only demo with its own database and synthetic data, enabled by `PROBELUNE_DEMO_MODE` and offered on the login page.
- English and Simplified Chinese privacy policy, available without signing in.

### Changed

- Web, desktop and mobile sessions last 180 days from sign-in. Previously mobile and paired sessions lasted 30 days and other sessions 8 hours. Existing sessions keep their original expiry.
- Builds read the version from the web package metadata and report it through `/healthz`.
- Container images use Node.js 26.13.1 and Alpine 3.24.4.

### Fixed

- Demo database initialization.

## [0.1.1] - 2026-11-03

The v0.1.1 source snapshot was refreshed on 2026-11-04.

### Added

- UDP monitors, filters by check type and an introduction to each protocol.
- Availability cells in monitor lists, monitor details and the public status page, with configurable lookback and cell duration. Missing observations stay separate from failed checks.
- Checks and diagnostics that originate from the dashboard host through a registered panel executor.
- Interface in English, Simplified Chinese, Traditional Chinese, Japanese, Korean, German, French and Spanish.
- Light, dark and system themes. Language and theme choices are remembered.
- Latest latency in its own monitor list column.

### Changed

- The overview groups health by server, separately from monitor management.
- Settings are split into sections, and audit history is paginated and localized.
- Narrow screens show target results as cards. Language, theme and source controls moved to the page header.
- Contracts dependency updated to `v0.1.1`; container web build uses Node.js 26.13.0.

### Fixed

- Responsive layout and result label problems, and low contrast in the dark theme.

## [0.1.0] - 2026-11-03

### Added

- Self-hosted Vue and Go dashboard with SQLite storage, role-based access and versioned v1 APIs.
- Continuous multi-node HTTP/HTTPS, TCP, ICMP and DNS monitoring with historical aggregation.
- Incidents, maintenance windows and immediate diagnostics.
- SMTP, signed Webhook with retries and optional self-managed FCM notifications.
- Node registration, client pairing and session management.
- Public status page, Docker and systemd deployment, and consistent backups of the database and its key.

[0.2.0]: https://github.com/sihuangtech/probelune-dashboard/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/sihuangtech/probelune-dashboard/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/sihuangtech/probelune-dashboard/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/sihuangtech/probelune-dashboard/releases/tag/v0.1.0
