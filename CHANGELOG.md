# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

> Release notes for **0.5.0 – 0.7.1** were auto-generated and live in
> [GitHub Releases](https://github.com/tamtom/play-console-cli/releases).

## [Unreleased]

## [1.1.0] - 2026-12-07

### Security

- The release binaries use Go 1.27.4.
- **Source builds:** Go 1.27.4 or newer is necessary.

### Added

- Four new commands for the purchases.subscriptionsv2 methods that Google
  added to the Android Publisher API:
  - `gplay purchases subscriptionsv2 activate-offer-targeting` and
    `deactivate-offer-targeting` turn targeting for a discounted offer on
    and off for a subscription purchase.
  - `gplay purchases subscriptionsv2 schedule-plan-transition` schedules a
    move to a different plan at the first renewal on or after
    `--earliest-time`. A `definite` transition cannot be canceled, so it
    needs `--confirm`.
  - `gplay purchases subscriptionsv2 cancel-plan-transition` cancels a
    `tentative` transition.
- The API manifest, the embedded schema, and `docs/api/discovery.json` now
  have the current Google revisions: 222 methods and 584 types.

### Changed

- The modules go to the latest versions, for example
  `google.golang.org/api` v0.317.0 and `golang.org/x/net` v0.63.0.

### Fixed

- `gplay android signing verify` gives the correct result for `.aab` files
  (#316). An unsigned bundle or a bundle with unsigned entries now fails.
  A bundle signed with a self-signed upload key now passes. The output
  shows `signer_owner` and `signer_sha256`, so you can compare them with
  the upload certificate in Play Console.
- `gplay vitals crashes query` and `gplay vitals performance` no longer
  fail with 400 when you do not give `--from` and `--to` (#307). Without
  `--to`, the window ends at the latest day with data. Without `--from`,
  the window starts 30 days before the end. A `--to` after the latest day
  with data is clamped, and a warning goes to stderr.
- `gplay users list` sends `pageSize=-1`. Play rejects all other values
  with "Pagination is not currently available".
- `gplay sync plan` no longer fails with 404 for a locale that has no
  listing on Play yet. The plan creates the listing and uploads its images.
- `gplay images plan`, `gplay images sync`, and the `gplay sync` commands
  skip `promoGraphic.png`. The Android Publisher API removed the
  `promoGraphic` image type and rejects it with 400.
- `gplay release` rejects positional arguments. Before, `gplay release
  status` gave the wrong error "either --bundle or --apk is required".
- Known Play API errors now show a hint for the real cause. Examples are
  an unsigned bundle (403), release notes that are too long (403), an edit
  that is closed, and the wrong `--changes-not-sent-for-review` value.
  Before, the hint for a 403 always said that the service account has no
  permission.

## [1.0.2] - 2026-10-22

### Security

- The release binaries use Go 1.27.3. Go 1.27.1 has 14 standard library
  vulnerabilities that `govulncheck` reports as reachable. They are in
  `crypto/tls`, `crypto/x509`, `html/template`, `mime/multipart`,
  `net/http`, and `os`.
- **Source builds:** Go 1.27.3 or newer is necessary.

## [1.0.1] - 2026-10-21

The 1.0.1 release workflow failed in the vulnerability scan. No binaries
exist for 1.0.1. Use 1.0.2, which contains all the 1.0.1 changes.

### Fixed

- `gplay status` no longer reports `degraded` for every app. Thanks to
  @HaukeSchnau (#302).
  - The slow start query sends the `startType` dimension, which Play requires.
  - The vitals window ends at the earliest daily freshness of the queried
    metric sets. Slow start and the battery metric sets can differ by a day.
  - For apps that are not games, status leaves out slow rendering and sets
    `rendering_skipped`.
  - The startup summary reports `latest_by_start_type` (COLD, WARM, HOT)
    instead of one `latest` row.
- `gplay vitals performance startup` works without `--dimension`. It always
  sends `startType`, and `--dimension` adds a second dimension (#302).
- The `iap create` help no longer lists `subscription` as a `purchaseType`.
  Google deprecated it in the `inappproducts` API. Use `gplay subscriptions`
  (#303).

### Changed

- Updated `google.golang.org/api` to `v0.307.0`, `golang.org/x/text` to
  `v0.43.0`, `golang.org/x/mod` to `v0.42.0`, `golang.org/x/term` to
  `v0.47.0`, and associated transitive dependencies (#298, #299, #301, #303).
- The API manifest uses the discovery revisions of 2026-10-21. No API
  methods changed (#303).

## [1.0.0] - 2026-09-26

### Upgrade notes

- **Windows:** `gplay update` in 0.10.0 cannot replace the running `.exe`.
  Run `install.ps1` again to install 1.0.0. On macOS and Linux,
  `gplay update` works.
- **Default output:** commands now print JSON by default, also in a
  terminal. Use `--output table` or `GPLAY_DEFAULT_OUTPUT=table` for tables.
- **Strict JSON input:** `--json` input now rejects unknown fields and extra
  JSON values.
- **Target SDK policy:** preflight, `validate` and `publish track` now use
  API 36 as the floor for mobile apps. A required `<uses-feature>` for watch,
  automotive, leanback or XR selects the floor for that app type.
  Use `--app-type` or `--min-target-sdk` to override it.
- **Rollouts:** `rollout resume` requires `--rollout` when the halted release
  has no fraction. `rollout update` requires a fraction greater than the
  current fraction, and does not resume a halted release.
- **Testers:** `testers update` requires `--confirm`, and `--emails` is
  rejected (#290).
- **Config:** `gplay init` writes `.gplay/config.json`. A local
  `.gplay/config.yaml` from an older `init` gives an error with the steps to
  recreate it. A global `~/.gplay/config.yaml` was never read. It is ignored,
  with a warning.
- **Package:** `GPLAY_PACKAGE` has priority over `GPLAY_PACKAGE_NAME`.
- **Exit codes:** a flag parse error now exits with code 2, not 1.
- **Source builds:** Go 1.27.1 or newer is necessary.

### Added

- Successful interactive commands suggest a newer stable release on stderr.
  The check uses a 24-hour cache, and a failed check waits one hour.
  Development builds, CI and piped commands skip the check. Set
  `GPLAY_NO_UPDATE` to `1`, `true` or `yes` to turn it off.
- Preflight reports a `billing_version` finding for a known expired Play
  Billing Library version.
- `validate` and `publish track` accept `--app-type` and `--min-target-sdk`.
- The release workflow can run from `workflow_dispatch` with a `version`
  input. This run builds and checks all assets, but does not publish.

### Changed

- Updated `google.golang.org/api` to `v0.298.0`, `golang.org/x/oauth2` to
  `v0.37.0`, `golang.org/x/text` to `v0.42.0`, `golang.org/x/term` to
  `v0.46.0` and `tablewriter` to `v1.1.5` (#281-#283, #285, #286).
- CI uses Go 1.27.1 and pinned lint tools (#284).
- The official API files and the permission help match the current Google
  discovery documents (#292).
- `subscriptions archive` is a stub that fails with a pointer to
  `baseplans deactivate`, because Google does not support subscription
  archiving.
- `init` writes only the values that you give, and stores an absolute key
  path.
- The release gate uses the offline API schema check. The live drift check
  stays in the weekly API Drift workflow.

### Fixed

- The global `--dry-run` flag now reaches every write path: HTTP writes,
  `workflow run` steps, `migrate fastlane`, `metadata push`, `sync`, local
  config, notifications and the updater.
- An invalid `--output` value now fails before the command changes anything.
  Commands that use `--output` for a directory are not affected.
- `rollout complete` and `--rollout 1` send a valid completed release. A
  halted release keeps its country targeting.
- `release`, `promote` and `publish track` reject `--rollout NaN`.
- Read-only requests retry on transient errors (#287). Pagination stops on a
  repeated page token (#288). Empty upload files fail before the API calls
  (#289). `release` applies `--listings-dir` and `--screenshots-dir` (#291).
- A flag parse error prints once.
- The root help lists `baseplans` and `onetimeproducts` under MONETIZATION.
- `doctor` accepts `GPLAY_PACKAGE` as a default package.
- Verification commands use the configured timeout and retries.
- `rtdn setup` continues to the IAM repair when the topic already exists.

### Security

- `gplay update` and both installers verify the SHA-256 checksum from
  `checksums.txt` before they replace the binary.
- The audit log, stderr, the JUnit report, webhook results and dry-run logs
  redact tokens, keys and other secrets. This includes the URL in a transport
  error and the value of `--param KEY=VALUE`.
- Dry-run shows a redacted prefix of a large JSON body. Redaction happens
  before the text is cut.

### Known limitations

- `validate` and `publish track` have no option to accept a Play Billing
  Library extension. An app with an extension for an expired version gets a
  blocking finding. `preflight --skip billing` skips the billing scanner.

## [0.10.0] - 2026-09-05

### Added

- A one-time GitHub star suggestion after a successful metadata push, edit commit, or release,
  shown on stderr only when `gh` is installed. Agents must obtain an explicit
  yes before running the suggested command. The CLI never waits for input or
  stars automatically; set `GPLAY_NO_STAR_PROMPT=1` to suppress the suggestion.
- `vitals errors issues` and `vitals errors reports` now accept inclusive UTC
  `--from` and `--to` date filters in `YYYY-MM-DD` format. Either bound can be
  supplied independently; invalid dates and reversed ranges fail before
  network access. Omitting both flags retains the last-24-hours default.

### Changed

- Updated `google.golang.org/api` to `v0.294.0`, `golang.org/x/text` to `v0.41.0`,
  and associated transitive dependencies.
- Updated the API-drift workflow to `actions/setup-python` v7 and the
  fixture-release workflow to `actions/setup-java` v6.

## [0.9.2] - 2026-08-25

### Security

- `GPLAY_API_BASE_URL` now accepts loopback hosts only. The API client attaches
  the OAuth bearer token to every request, so a non-loopback value made the CLI
  send a live Google access token to that host. Any other value is now refused
  with an error instead of being ignored. The command fails closed, because a
  silent fallback would let a hermetic test reach the real Play API. The
  variable is for local testing only and is documented as such.

### Fixed

- `gplay external-transactions create` now sends the parent in the official
  `applications/{packageName}` format. The command sent a bare package name, so
  every call went to the wrong URL and failed. The `get` and `refund`
  subcommands were already correct.

### Testing

- Verified all 218 official Google Play API methods against the live discovery
  documents and confirmed each one is reachable from a command.
- Added request-path tests for the three `external-transactions` subcommands.
  The package had no tests before.
- Expanded the live smoke suite from 10 to 20 commands and added a hermetic
  sandbox for black-box tests of the compiled binary.

## [0.9.1] - 2026-08-24

### Fixed

- Release binaries now read the canonical linker-injected version, commit, and
  build date instead of reporting `dev (commit: unknown, date: unknown)`.
  v0.9.1 supersedes the affected v0.9.0 binaries; command behavior and API
  compatibility are otherwise unchanged.

### Testing

- Added a black-box regression test that builds and executes the real CLI with
  release linker metadata.
- The release workflow now executes the Linux amd64 artifact and requires its
  exact version output before publishing any release.

## [0.9.0] - 2026-08-24

### Added

- Added 58 command paths across policy-safe Google Play automation and local
  Android tooling. New command families include `android`, `app-signing`,
  `app-stores`, `bootstrap`, `capabilities`, `experiments`, `insights`,
  `install-skills`, `integrity`, `schema`, `search`, and `verification`.
- Added reviewed discovery coverage for 218 methods and 566 types across eight
  official Google Play API families, with a credential-free drift gate.
- Added official Orders batch retrieval and refund-review submission, Checks
  repository scans, Play Developer Reporting metric sets and release filters,
  Play Integrity decoding/device recall, Developer ID verification, and Play
  Games global tester-data resets.
- Added deterministic metadata and image plan/apply/run transactions with
  content hashes, remote preconditions, sealed receipts, reconciliation, and
  resumable execution.
- Added offline app-content readiness validation, Android build/signing and
  screenshot helpers, local command/schema discovery, verified skill
  installation, and daily/weekly report insights.
- Added explicit bounded workflow retry and timeout policies, per-attempt
  diagnostics, definition fingerprints, and ambiguity-safe resume behavior.

### Changed

- Updated `google.golang.org/api` to `v0.293.0` and protobuf to `v1.36.12`.
- Raised the source-build toolchain requirement from Go 1.25.8 to the patched
  Go 1.25.13 release. Published binaries continue to cover macOS amd64/arm64,
  Linux amd64/arm64, and Windows amd64.
- `orders batch-get` now uses Google's official batch endpoint, deduplicates
  input IDs, and enforces the documented 1,000-ID request limit.
- Root help, docs, search, and completion now share one lazy command catalog.
- Config, workflow state, metadata, generated docs, and update installation use
  atomic, symlink-safe filesystem operations.
- Readiness validation now runs the complete offline artifact preflight and can
  validate an explicit inventory for Console-only app-content declarations.

### Security

- No private Play Console RPCs, authenticated browser automation, cookie/session
  import, or automated legal-agreement acceptance are used. Console-only app
  creation, first upload, ordinary signing enrollment, agreements, and
  experiment lifecycle/results remain explicit manual steps.
- Added fail-closed scope gates for registered third-party app stores,
  enterprise self-hosted KMS App Signing, Device Recall, and destructive global
  Play Games resets.
- Added no-replay handling for ambiguous App Signing outcomes, reviewed upload
  manifests for Checks repository scans, credential isolation in CLI tests, and
  redaction of `--json` audit arguments.

### Compatibility notes

- No existing command or flag was removed or renamed, and `cmd.Run` remains
  source compatible.
- Workflow state created before v0.9.0 has no definition fingerprint and cannot
  be resumed safely; start a fresh workflow run after upgrading.
- Workflow JSON adds fingerprint/status fields, so strict schema consumers must
  accept the additive fields.
- `validate --strict` can now fail on newly detected artifact, listing-quality,
  or missing app-content-inventory warnings.
- Writes through symlinked destination components are now rejected by design.


## [0.8.1] - 2026-08-06

### Fixed

- `gplay deobfuscation upload --type nativeCode` no longer fails with HTTP 400.
  The type was lowercased for validation and the lowercased value was then reused
  to build the request, so the API received `nativecode` and rejected it. `--type`
  is still matched case-insensitively, but the value is now sent in the exact
  casing the API defines. `--type proguard` was unaffected. ([#253](https://github.com/tamtom/play-console-cli/issues/253))

## [0.8.0] - 2026-07-26

### Added

#### Offline preflight engine — `gplay preflight`

`preflight` now decodes `AndroidManifest.xml` for real instead of matching
substrings, and runs nine independently selectable scanners with no API calls
and no credentials.

- **Manifest decoding** — binary AXML (`internal/preflight/axml.go`) for APKs and
  aapt2 protobuf `XmlNode` (`internal/preflight/protoxml.go`) for App Bundles,
  normalized into one typed model (`internal/preflight/manifest.go`). Optional
  attributes are tri-state, so *absent*, *explicitly false*, and *not statically
  determinable* stay distinguishable.
- **`manifest`** — `debuggable`, `testOnly`, exported components missing
  `android:exported` on `targetSdk` 31+, exported providers granting URI
  permissions, foreground service types without their matching Android 14
  permission, cleartext traffic, `allowBackup`, package/version sanity.
- **`permissions`** — 23 restricted permissions requiring a Play declaration,
  18 sensitive permissions requiring a Data safety disclosure, legacy storage
  permissions on modern targets, duplicates, deprecated permissions. Findings
  carry Play policy documentation links.
- **`native_libs`** — missing `arm64-v8a`, **16 KB memory page alignment** read
  from real ELF program headers via `debug/elf`, unstripped debug symbols,
  `extractNativeLibs="true"`.
- **`metadata`** — listing text limits plus **real screenshot pixel dimensions**,
  aspect ratio, count, and icon/feature-graphic sizes. Enabled by
  `--listings-dir`.
- **`secrets`** — 14 credential patterns, shipped keystores and `.pem` files,
  `.git`/`.env` leakage; also scans dex string data with bounded chunked reads.
- **`billing`** — Play Billing vs. third-party payment processors,
  `com.android.vending.BILLING` declared without an implementation.
- **`privacy`** — 40+ analytics/attribution/ads SDK signatures and `AD_ID`
  permission consistency against `targetSdk` 33+.
- **`policy`** — target API level floor, restricted services (accessibility,
  VPN, device admin, notification listener), APK-vs-AAB upload format.
- **`size`** — download size budget, dex fragmentation, payload breakdown.

#### New flags

- `--listings-dir` — validate a Fastlane-style listings directory in the same pass
- `--only` / `--skip` — comma-separated scanner selection
- `--list-scanners` — print the available scanner IDs and exit
- `--min-target-sdk` — override the target API level floor without a rebuild

### Changed

- `preflight` text output now groups findings per scanner, reporting `ok`,
  `skipped (reason)`, or the finding count for every scanner that ran.
- The `google_api_key` secret pattern is now a **warning** rather than an error.
  Android apps legitimately embed Maps and Firebase `AIza…` keys; the defence is
  key restriction, not absence. Hard credentials (private keys, service-account
  JSON, `sk_live_`, GitHub/Slack tokens) remain errors.

## [0.4.5] - 2026-02-26

### Added

#### New Commands
- `gplay purchase-options batch-update-states` — Batch activate/deactivate one-time product purchase options
- `gplay purchase-options batch-delete` — Batch delete one-time product purchase options
- `gplay otp-offers list` — List offers for a purchase option
- `gplay otp-offers activate` — Activate an OTP offer
- `gplay otp-offers deactivate` — Deactivate an OTP offer
- `gplay otp-offers cancel` — Cancel an OTP offer
- `gplay otp-offers batch-get` — Get multiple OTP offers
- `gplay otp-offers batch-update` — Batch update OTP offers
- `gplay otp-offers batch-update-states` — Batch activate/deactivate/cancel OTP offers
- `gplay otp-offers batch-delete` — Batch delete OTP offers
- `gplay subscriptions batch-get` — Get multiple subscriptions by product IDs
- `gplay subscriptions batch-update` — Batch update multiple subscriptions

### Fixed
- `onetimeproducts create` now sets `AllowMissing(true)` on the Patch call (required for creation) and supports `--regions-version`
- `onetimeproducts patch` now supports `--regions-version` and `--allow-missing` flags

## [0.4.4] - 2026-02-18

### Added

#### New Commands
- `gplay release-notes generate` — Generate release notes from git history with `--since-tag`/`--since-ref`, auto-truncation to Google Play's 500-char limit

#### New Packages & Utilities
- **Spinner** (`internal/cli/shared/spinner.go`) — Braille spinner on stderr during API calls; TTY-gated, disabled when `GPLAY_DEBUG` or `GPLAY_SPINNER_DISABLED` is set
- **JUnit CI reports** (`internal/cli/shared/junit_report.go`) — `--report junit --report-file results.xml` flags for CI integration
- **Error classification** (`internal/cli/shared/errfmt/`) — `Classify(err)` auto-detects 401/403/404/timeout errors with actionable hints
- **SanitizeTerminal** (`internal/output/sanitize.go`) — Strips ANSI escapes and control chars from table output
- **SecureOpen** (`internal/secureopen/`) — Path-validated file opening with symlink resolution and directory boundary checks
- **OptionalBool** (`internal/cli/shared/optionalbool.go`) — Tri-state boolean flag type (`unset`/`true`/`false`) implementing `flag.Value`

#### Documentation & Tooling
- `llms.txt` — LLM-friendly project summary at repo root
- `.golangci.yml` — Curated linter config with `govet`, `staticcheck`, `unused`, `ineffassign`, `misspell`, `unparam`, `errorlint`

### Fixed
- Use `errors.Is`/`errors.As` throughout codebase (errorlint compliance)
- Octal literal format (`0o644`) for Go 1.13+ compatibility

## [0.4.3] - 2026-02-15

### Changed

#### Reports — Real GCS-Based Implementation
- `gplay reports financial list/download` now fetches real report files from Google Cloud Storage bucket `pubsite_prod_rev_<developer_id>`
- `gplay reports stats list/download` now fetches real statistics CSVs from GCS
- Added `--developer` flag (required) to stats commands for bucket name construction
- `--package` is now optional for `stats list` (filters results) and required for `stats download`
- Date range filtering via `--from`/`--to` extracts YYYYMM from filenames
- Download writes files to `--dir` with JSON summary output
- New `internal/gcsclient` package — thin GCS client reusing the same credential resolution pattern as `playclient` and `reportingclient`
- GCS mock tests using `httptest` for listing, filtering, and download verification

## [0.4.2] - 2026-02-15

### Added

#### New Commands
- `gplay apps list` - List apps accessible by service account
- `gplay init` - Initialize project configuration with `.gplay/config.yaml`
- `gplay docs generate` - Generate markdown command reference
- `gplay vitals crashes` - View crash clusters and reports (Play Developer Reporting API)
- `gplay vitals performance` - View performance metrics (startup, rendering, battery)
- `gplay vitals errors` - View error issues and reports
- `gplay users` - Manage developer account users (list, create, update, delete)
- `gplay grants` - Manage per-app permission grants (create, update, delete)
- `gplay update` - Self-update the CLI binary
- `gplay notify send` - Send webhook notifications (Slack, Discord, generic)
- `gplay migrate fastlane` - Migrate from Fastlane metadata format
- `gplay reports financial` - Financial reports (list/download)
- `gplay reports stats` - Statistics reports (list/download)
- `gplay listings locales` - List available locales with validation

#### Enhancements
- Real table output using `text/tabwriter` for `--output table`
- ANSI color utilities with `NO_COLOR` environment variable support
- "Did you mean?" command suggestions for typos
- `GPLAY_DEFAULT_OUTPUT` environment variable support
- `--dry-run` flag for all commands (intercepts write HTTP methods)
- `--video` flag for listings with YouTube URL validation
- `--fix` and `--confirm` flags for `auth doctor`
- Progress indicators for file uploads
- Enhanced `release` command with `--listings-dir`, `--screenshots-dir`, and plain text release notes
- Full locale validation for listings commands

#### Testing & Developer Experience
- `testutil` package with shared test helpers and fixtures
- `cmdtest` package for black-box CLI testing
- `httptest`-based API mocking for unit tests
- Comprehensive test coverage across all CLI commands (500+ tests)
- Integration test build tags (`-tags integration`)
- Pre-commit git hooks (`make install-hooks`)
- `GPLAY.md` auto-generated command reference

#### CI/CD
- Main branch CI workflow for post-merge checks
- Security scanning workflow with gosec

#### Documentation
- `docs/API_NOTES.md` - Google Play API quirks and gotchas
- `docs/api/discovery.json` - API spec tracking with endpoint index
- `docs/GO_STANDARDS.md` and `docs/TESTING.md` guides

## [0.4.0] - 2025-02-05

### Removed
- Browser OAuth login flow (requires custom OAuth client which is not available)
- `--client-id`, `--client-secret`, `--timeout` flags from `auth login`

### Changed
- `auth login` now requires `--service-account` flag
- Updated Agents.md documentation to reflect service-account-only authentication

## [0.3.1] - 2025-02-05

### Changed
- Updated README with detailed step-by-step service account setup instructions
- Clarified that service accounts are required (browser OAuth requires custom client)

## [0.3.0] - 2025-02-05

### Added
- `apks addexternallyhosted` - Add externally hosted APKs without uploading
- `tracks create` - Create custom release tracks
- `purchases productsv2 get` - Get purchase details using v2 API
- `onetimeproducts` - Full one-time products management (list, get, create, patch, delete, batch operations)

### Improved
- API coverage increased to 89% (32/36 resources)

## [0.2.0] - 2025-02-05

### Added
- Browser-based OAuth login - `gplay auth login` now opens your browser for authentication
- `Agents.md` documentation for AI coding agents
- Agent Skills section in README with link to [gplay-cli-skills](https://github.com/tamtom/gplay-cli-skills)

### Changed
- `gplay auth login` defaults to browser OAuth flow
- Service account auth moved to `gplay auth login --service-account <path>`
- `CLAUDE.md` now references `Agents.md`

## [0.1.0] - 2025-02-05

### Added
- Initial release
- Authentication: service account and OAuth profiles
- Edit lifecycle: create, get, validate, commit, delete
- Bundle and APK upload/list
- Track management: list, get, update, patch
- Store listings: CRUD operations by locale
- Images: upload, delete, list by type
- Reviews: list, get, reply
- High-level commands: release, promote, rollout
- Monetization: in-app products, subscriptions, base plans, offers
- Purchase management: orders, product/subscription verification
- FastLane integration: sync, import/export, validate
- Shell completion: bash, zsh, fish, powershell
- Self-update mechanism
- Homebrew tap distribution
