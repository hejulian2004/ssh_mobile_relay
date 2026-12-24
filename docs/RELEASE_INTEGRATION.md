> Last updated: 2026-12-24

# Release Integration

Every PR merged into `main` (or manual `workflow_dispatch`) triggers
[`.github/workflows/release.yml`](../.github/workflows/release.yml):

- Resolves the next `v<major>.<minor>.<patch>` tag from `VERSION` and existing
  `v*` tags using `scripts/next_release_version.py`.
- Generates Chinese release notes via `scripts/generate_release_notes.py`.
- Publishes `ssh_mobile_relay-<tag>-linux-{amd64,arm64}.tar.gz` (containing
  `relay`, `admin`, `agent-gateway`, `sandbox-orchestrator`) and
  `SHA256SUMS.txt` on GitHub Releases.
- Pushes `ghcr.io/hejulian2004/ssh_mobile_relay:<tag>`,
  `ghcr.io/hejulian2004/ssh_mobile_relay_admin:<tag>`, and
  `ghcr.io/hejulian2004/ssh_mobile_relay_agent_gateway:<tag>` (plus `:latest`).
