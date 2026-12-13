# ttg-go

The Go code that Teletype Games' tools share, by Teletype Games. One repository, one Go module per folder,
each released on its own with a tag that carries the folder as prefix (`wecp/v1.0.0`), so a program pulls in only
what it uses.

| Module | Import path | What |
|---|---|---|
| `wecp` | `git.teletypegames.org/libs/ttg-go/wecp` | WECP, the WarpEngine Catalog Protocol: its types, the reading of older engines' answers, and a reading client |
| `tui` | `git.teletypegames.org/libs/ttg-go/tui/i18n`, `…/tui/keys` | for terminal programs: the texts in English and Hungarian, the key bar and the help screen's key list (lipgloss) |
| `c64` | `git.teletypegames.org/libs/ttg-go/c64` | the C64's colours with their PETSCII codes, the VICE palettes, screen codes ↔ PETSCII ↔ Unicode |
| `ttg` | `git.teletypegames.org/libs/ttg-go/ttg/style` | Teletype Games' own: the colours of the website's tokens (light and dark) as lipgloss styles |

Documentation: https://wiki.teletypegames.org/development/common-libs/ttg-go

## Wiring

```sh
go get git.teletypegames.org/libs/ttg-go/wecp@v1.0.0
go get git.teletypegames.org/libs/ttg-go/tui@v1.0.0 git.teletypegames.org/libs/ttg-go/c64@v1.0.0 git.teletypegames.org/libs/ttg-go/ttg@v1.0.0
```

The repository is public, so the public Go proxy serves the modules like any other. `GOPRIVATE=git.teletypegames.org`
fetches them straight from the forge instead (a tag the proxy has not seen yet).

## Contract

- `wecp`: every answer is read as WECP api 6 (an older engine's `cartridge` kind and `externalLinks` are
  renamed by `Normalize`), the service descriptor as api 9. Every call goes through the `Fetcher` interface,
  so a program with its own HTTP client (signed in, rebased) gives that instead of `wecp.Client`.
- `tui/i18n`: one catalog per language, English the fallback; a program's test calls `i18n.Missing` so that
  no language lacks a key. `tui/keys` takes its look as a `keys.Style`.
- `c64`: a screen code is 0–127 (bit 7 reverse video); `ScreenCodeOf` gives the upper case set.
- `ttg` is the only module that is particular to Teletype Games; `wecp`, `tui` and `c64` never refer to it
  (`tools/check-core-ttg.sh`).

## Development

`make check` runs gofmt, `go vet`, the tests and revive (every exported identifier documented) on every
module, and the core/ttg check; CI runs the same on every push. A tag `<module>/vX.Y.Z` must match
`<module>/VERSION`.

## Licence

MIT, see `LICENSE`.
