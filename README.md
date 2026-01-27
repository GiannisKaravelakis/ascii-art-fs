# ascii-art-fs

A small Go command-line tool that renders text as ASCII art using three banner styles: `standard`, `shadow`, and `thinkertoy`.

**Overview**
- **What:** Render printable ASCII strings to multi-line ASCII art using banner files in `data/`.
- **Language:** Go

**Requirements**
- Go 1.18+ (or any recent Go toolchain)

**Install**
- Clone the repository and run from the project root.

**Usage**
- Basic run: `go run ./cmd "Your text"`
- Select banner: `go run ./cmd "Your text" standard|shadow|thinkertoy`
- Examples:
  - `go run ./cmd "Hello" standard`
  - `go run ./cmd "Hello\nWorld" shadow`

Notes:
- If no banner is provided the program defaults to `standard`.
- The program validates input characters and accepts printable ASCII characters only (ASCII 32 to 126).

**Banner data files**
- The ASCII banners are stored in the `data/` folder: [data/standard.txt](data/standard.txt), [data/shadow.txt](data/shadow.txt), [data/thinkertoy.txt](data/thinkertoy.txt).

**Project structure**
- `cmd/main.go`: CLI entrypoint and argument parsing. See [cmd/main.go](cmd/main.go).
- `internal/dictionary.go`: Reads banner file and builds a map of rune -> []string. See [internal/dictionary.go](internal/dictionary.go).
- `internal/transform.go`: Transforms input string into ASCII art using the dictionary. See [internal/transform.go](internal/transform.go).
- `data/`: Banner files with ASCII art definitions.

**Testing**
- Run unit tests with: `go test ./...`

**Implementation notes**
- Supported characters are derived from a lookup string in `internal/dictionary.go` and correspond to printable ASCII (space through `~`).
- Multi-line input is supported when the input contains the literal sequence `\n` (the program splits on that sequence before rendering).

**Contributing**
- Feel free to open issues or PRs. Small improvements: better argument parsing, improved error messages, or adding more banners.

**License**
- 
Licensed under the MIT License. See the [`LICENSE`](LICENSE) file for details.

