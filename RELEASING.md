# Publishing Eitri

[Release packages](.github/workflows/release.yml) publishes stable GitHub releases and updates **only** `bucket/eitri.json` on `main`. Homebrew is maintained separately in [veryshyjelly/homebrew-tap](https://github.com/veryshyjelly/homebrew-tap). Do not commit a formula or a cross-repository write credential here.

## Before tagging

Run from a clean checkout with the Go version in `go.mod`, Python 3 and GoReleaser v2.19.0:

```sh
go test ./...
go vet ./...
go test -race ./...
python3 -m unittest discover -s scripts -p 'test_*.py'
goreleaser check
goreleaser release --snapshot --clean
```

The last command replaces `dist/` without publishing. Test the snapshot binary with the [offline example](README.md#try-it-without-a-browser). Confirm `--version` and the archive naming in [.goreleaser.yaml](.goreleaser.yaml).

## Stable release

1. Wait for CI on the intended commit. Choose a **new** `vMAJOR.MINOR.PATCH` tag; never move a published tag. The workflow rejects prereleases. Confirm Actions has `contents: write` for releases and the Scoop update.
2. When authorized, publish the tag. The workflow tests, builds and publishes macOS/Linux tarballs and Windows ZIPs (amd64 and arm64), the source archive and `checksums.txt`.
3. Check that the Scoop commit landed. The generator verifies both Windows ZIPs against the release checksums before writing the manifest. The tap checks stable releases independently on its schedule or by manual dispatch. Check its workflow and formula there.

## Recovering a failed Scoop update

If the assets were published but the manifest commit failed, download both Windows ZIPs and `checksums.txt` from that release to `dist/`. Replace the example tag with the exact published version:

```sh
python3 scripts/package_managers.py --tag v1.1.1
```

Review `dist/package-managers/bucket/eitri.json`, copy it to `bucket/eitri.json`, and use the normal review process. Do not republish assets to repair a manifest. Manual release dispatch is for an existing stable tag that failed **before** publication.
