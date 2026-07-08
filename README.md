# ascii-art-output

An extension of the ascii-art project that writes the generated ASCII art to a
file instead of (or in addition to) printing it to the terminal.

---

## Usage

```console
go run . [OPTION] [STRING] [BANNER]

EX: go run . --output=<fileName.txt> something standard
```

| Argument | Description |
|---|---|
| `--output=<fileName.txt>` | *(optional)* Write output to this file instead of stdout |
| `STRING` | The text to convert into ASCII art |
| `BANNER` | *(optional)* `standard` \| `shadow` \| `thinkertoy` (default: `standard`) |

---

## Examples

```console
# Write "hello" in the standard banner to banner.txt
go run . --output=banner.txt "hello" standard
cat -e banner.txt

# Write a shadow-style greeting to a file
go run . --output=banner.txt "Hello There!" shadow
cat -e banner.txt

# Still works without the flag — prints to stdout
go run . "hello" standard

# Only the string is required (defaults to standard banner)
go run . "hello"
```

---

## Setup — Banner Files

The banner files are **not** included in this repository. Copy them from your
existing `ascii-art` project into the `banners/` directory:

```
banners/
├── standard.txt
├── shadow.txt
└── thinkertoy.txt
```

```console
# Example — adjust the source path to match your layout:
cp ../ascii-art/standard.txt   banners/
cp ../ascii-art/shadow.txt     banners/
cp ../ascii-art/thinkertoy.txt banners/
```

---

## Running Tests

```console
go test -v ./...
```

Tests that require the banner files are automatically skipped when the
`banners/` directory is absent, so the flag-parsing and error-handling tests
always run cleanly.

---

## Good Practices Followed

- All logic separated into focused, single-responsibility functions
- Errors returned rather than handled silently
- All error output goes to `os.Stderr`; normal output goes to `os.Stdout`
- Non-zero exit codes on all error paths
- Full unit-test coverage for flag parsing, art generation, and file writing

---

## Author

SAMUEL JIREH