# hr: human-readable sizes

`hr` turns numbers in text into human-readable sizes: 1536 becomes 1.5K. It reads files or standard input line by line, converts the numbers in the columns you pick, and leaves everything else on the line, including the spacing, as it was.

It replaces [`humanReadable.pl`](https://github.com/duanemay/bintools/blob/main/humanReadable.pl) from bintools and accepts the same arguments.

## Install

```bash
brew install duanemay/tap/hr
```

Use the full `duanemay/tap/hr` name: Homebrew has an unrelated `hr` (a horizontal-rule tool) of its own. Or build it with Go 1.26 or later: `go install github.com/duanemay/humanReadable@latest` (the binary is then called `humanReadable`).

## Use

```bash
ls -l | hr -c 5          # file sizes in column 5
du -k * | hr -u K        # du -k prints kilobytes
df -k | hr -a -u K       # every number on each line
echo "1.5G 512M" | hr -r -a   # back to bytes: 1610612736 536870912
hr 5 < listing.txt       # old humanReadable.pl style: column, then unit
```

| Option | What it does |
|---|---|
| `-c`, `--column LIST` | Columns to convert, counted from 1: `5` or `2,5`. Default 1. |
| `-a`, `--all` | Convert every number on the line. |
| `-u`, `--unit UNIT` | The unit the numbers are already in: K, M, G, T, P or E. |
| `--si` | Powers of 1000 (k, M, G) instead of 1024. |
| `-d`, `--decimals N` | Digits after the decimal point. Default 1. |
| `-s`, `--suffix TEXT` | Text after the prefix: `-s B` gives `1.5KB`. |
| `-r`, `--reverse` | Turn sizes like `1.5G` or `2MiB` back into whole numbers. |
| `-v`, `--version` | Print the version. |

Numbers below one step (1024, or 1000 with `--si`) are left as they are. Only whole numbers are converted; text, dates and decimals are not touched.

### Changes from humanReadable.pl

- Converts only the chosen column. The Perl script replaced the first matching text anywhere on the line, so `1536 1536` with column 2 changed column 1.
- Any unit works: the Perl script treated every unit as K.
- Adds `--si`, `--decimals`, `--suffix`, several columns, `--all` and `--reverse`.

## Develop

```bash
go test ./...
go build -o hr .
```

Releases: Actions > Release > Run workflow. It tags the next version, builds macOS (Apple Silicon) and Linux binaries with GoReleaser, and updates the `hr` cask in [duanemay/homebrew-tap](https://github.com/duanemay/homebrew-tap). It needs the `GH_PAT` secret, a token that can push to this repo and to the tap.
