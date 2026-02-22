# LiGMA on SpecKit

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

:warning: **This project is a knock-off of project [LiGMA](https://github.com/tommaso-meledina/ligma), created from scratch based on the same initial requirements in order to compare results achieved with BMAD (original `LiGMA` project) against results achieved with SpecKit (this project).**

Features between the two projects are not exactly the same (the BMAD-generated project has more).

---

## Install

**From source** (requires Go 1.24+):

```bash
go build -o ligma ./cmd/ligma && sudo mv ligma /usr/local/bin/ligma
```

---

## Usage

:warning: **If you _actually_ need a license generation assistant, you're better off using the original one at [LiGMA](https://github.com/tommaso-meledina/ligma).**

- List licenses: `ligma ls`
- View full text of a license: `ligma get <SPDX-ID>`
- Write license to a file: `ligma write <SPDX-ID>` (writes to `LICENSE` in the current directory) or `ligma write <SPDX-ID> <path>` (where `<path>` must be an existing directory).

Run `ligma <cmd> --help` for flags supported by your shell wrapper, and `ligma help` for command usage and exit-code meanings.

---

## Commands

| Command | Description | Flags / notes |
| --- | --- | --- |
| ls | List available SPDX license IDs from the upstream SPDX source. | none |
| get `<id>` | Fetch and print the full license text for an SPDX ID (case-insensitive lookup). | none |
| write `<id>` `[path]` | Fetch the license by ID and write it to a file named `LICENSE` in the target directory. If no path is provided, writes to the current directory. | `<path>` must be an existing directory |
| help | Show command usage and exit codes. | none |

---

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Success |
| 1 | Usage error (invalid command or malformed args) |
| 2 | Not found error (unknown license ID) |
| 3 | Source access failure (upstream SPDX fetch failed) |
| 4 | File write failure (invalid/unwritable target directory, or write error) |

---

## Notes

- SPDX data is fetched live from upstream on each command invocation.
- `write` always outputs a file named `LICENSE` (no extension).
- This project does not include local config/favorites/cache behavior described in the original `tommaso-meledina/ligma` repository.

---

## License

MIT
