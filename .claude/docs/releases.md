# Releases and updates

The full release steps for people are in `CONTRIBUTING.md` (Making a release).
These are the rules that must not break.

## Files

FMOS ships as one portable program per computer on GitHub Releases. There is
no installer. Users can keep it in any folder they own, including Downloads.

| File | Runs on | `GOOS`/`GOARCH` |
| --- | --- | --- |
| `fmos-x64.exe` | Windows on Intel or AMD | `windows/amd64` |
| `fmos-arm64.exe` | Windows on ARM | `windows/arm64` |
| `fmos-macos` | macOS on Apple Silicon | `darwin/arm64` |
| `fmos-linux` | Linux on Intel or AMD | `linux/amd64` |

Use exactly these names everywhere: builds, release assets, the website, and
the update checker. Never add a version or hash to a name. Releases currently
include the first three plus `SHA256SUMS.txt`.

## Builds

- `build/dev/`: development builds. They report the next version with `-dev`
  (`var version` in `cmd/fmos/main.go`, such as `0.1.3-dev`), which counts as
  older than that release. Never upload them.
- `build/release/vX.Y.Z/`: made only by `scripts/release.sh X.Y.Z` or
  `scripts/release.ps1 X.Y.Z`, from committed code, with `-trimpath`, plus
  `SHA256SUMS.txt`. Only these files go to GitHub.
- The two scripts must stay in step: change one, change the other the same
  way. Keep `release.ps1` plain ASCII (Windows PowerShell 5.1 misreads other
  characters in files without a BOM).
- After a release, bump `version` to the next `-dev`, update the version in
  the file details (below), and commit both.

## Icon and file details

The icon and the details Windows shows (name, GioMonci, version) are in
`cmd/fmos/rsrc_windows_amd64.syso` and `_arm64.syso`, which `go build` picks up
by itself. They are committed, so building FMOS needs no extra tool. Rebuild
them from the repository root after changing `winres/`, and for every new
version (without `-dev`):

```bash
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64,arm64 --out cmd/fmos/rsrc --product-version 0.1.6 --file-version 0.1.6
```

- `winres/winres.json` holds the details and the list of icon sizes.
- `go run winres/make-icon.go` draws the icon in every size.
- `docs/icon.png`, the website's icon, is a copy of `winres/icon96.png`.
- The release scripts stop if the version in the details is not the release's.
- These details are only text. Windows still says "unknown publisher" until
  releases are signed.

## Updates

- FMOS checks GitHub's latest release in the background. The check never
  blocks the menu, and being offline is normal, not an error.
- It updates only after the user confirms. Never silently.
- Downloads come only from `https://github.com/GioMonci/FMOS/releases/download/`.
- Verify the SHA-256 checksum before replacing the running program. If any
  step fails, keep the current version working.
- The old program is kept as `<program>.old` until the next start. FMOS cannot
  quit while an update installs.
