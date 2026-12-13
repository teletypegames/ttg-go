# ttg-go

The Go code that Teletype Games' tools share, by Teletype Games. One repository, one Go module per folder,
each released on its own with a tag that carries the folder as prefix (`wecp/v1.0.0`), so a program pulls in only
what it uses.

| Module | Import path | What |
|---|---|---|
| `wecp` | `git.teletypegames.org/libs/ttg-go/wecp` | WECP, the WarpEngine Catalog Protocol: its types, the reading of older engines' answers, and a reading client |

Documentation: https://wiki.teletypegames.org/development/common-libs/ttg-go

## Wiring

```sh
go get git.teletypegames.org/libs/ttg-go/wecp@v1.0.0
```

The modules are not on the public Go proxy: a program sets `GOPRIVATE=git.teletypegames.org` (in its
Makefile, `export GOPRIVATE = git.teletypegames.org`, so that CI has it too).

## Contract

- `wecp`: every answer is read as WECP api 6 (an older engine's `cartridge` kind and `externalLinks` are
  renamed by `Normalize`), the service descriptor as api 9. Every call goes through the `Fetcher` interface,
  so a program with its own HTTP client (signed in, rebased) gives that instead of `wecp.Client`.
- The general modules never refer to the TTG-specific ones (`tools/check-core-ttg.sh`).

## Development

`make check` runs gofmt, `go vet`, the tests and revive (every exported identifier documented) on every
module, and the core/ttg check; CI runs the same on every push. A tag `<module>/vX.Y.Z` must match
`<module>/VERSION`.

## Licence

MIT, see `LICENSE`.
