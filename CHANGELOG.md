# Changelog

## v0.2.0-preview.2 (in progress)

- Restore `wsl_proxy_loopback` detection when Windows uses a succeeding loopback WinINET system proxy.
- Report a peer address family that hangs past the dial grace timer as `tcp_timeout` instead of `skip` so blackholed IPv6 stacks surface `ipv6_failed`.
- Synchronize concurrent CLI `--watch` + `--wsl` progress writes with a mutex.
- Support semver prerelease tags in `model.Version`, `scripts/build.py`, and CI workflows while keeping numeric Windows resource versions.
- Expand `wsl.yml` path triggers to include shared packages compiled into `cmd/companion`.

## v0.2.0-preview.1 (published pre-release)

- Model the SOCKS5/SOCKS5H target DNS distinction without transmitting credentials or silently falling back to another DNS mode.
- Require comparable evidence for Windows/WSL loopback proxy diagnosis.
- Report sanitized WSL collection failures separately from network failures.
- Improve cross-run diagnostic comparison and evidence export.
- Gate maintainer-requested publication on successful exact-commit validation and actual Windows package startup checks.

Note: `v0.2.0-preview.1` was published from commit `7207600` with `[skip ci]`; native Windows and WSL 2 validation still require GitHub Actions CI runs.

## v0.1.0

Initial public Windows and Linux/WSL CLI release. Historical validation: [docs/validation.md](docs/validation.md).
