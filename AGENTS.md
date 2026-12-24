> Last updated: 2026-12-24

# Repository Maintenance Rules

- Module path stays `github.com/ssh-mobile/relay` during extraction.
- Do **not** edit `contracts_vendor/telemetry/`, `protocol_vendor/relay_v2/`,
  `internal/relay/v2/relay_v2.pb.go`, or
  `internal/telemetry/generated/telemetry_contract.go` directly; sync from
  `hejulian2004/ssh_mobile` via `check_relay_vendor.sh --sync` (or `.ps1`) and
  the canonical generators.
- Keep runtime secrets out of source, logs, tests, fixtures, and `.env.example`.
- Maintained Markdown begins with `> Last updated: YYYY-MM-DD` (English) or
  `> 最新更新时间：YYYY-MM-DD` (Chinese).
