# Changelog

## v0.2.0 (local release candidate, not published)

- Model the SOCKS5/SOCKS5H target DNS distinction without transmitting credentials or silently falling back to another DNS mode.
- Require comparable evidence for Windows/WSL loopback proxy diagnosis.
- Report sanitized WSL collection failures separately from network failures.
- Improve cross-run diagnostic comparison and evidence export.
- Gate maintainer-requested publication on successful exact-commit validation and actual Windows package startup checks.

See the version-specific verification results and limitations; neither the local candidate nor the workflow source implies that new GitHub Actions runs succeeded.

## v0.1.0

Initial public Windows and Linux/WSL CLI release. Historical validation: [docs/validation.md](docs/validation.md).
