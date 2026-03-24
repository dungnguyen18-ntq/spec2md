# spec2md

A command-line tool written in Go that converts specification files (JSON/YAML) to Markdown documentation.

## Requirements

- Go 1.21 or later

## Installation

```bash
go install github.com/dungnguyen18-ntq/spec2md@latest
```

Or build from source:

```bash
git clone https://github.com/dungnguyen18-ntq/spec2md.git
cd spec2md
go build -o spec2md .
```

## Usage

```
spec2md [options] <input-file>

Options:
  -o string   output file (default: stdout)
  -h          show help
```

### Examples

Convert a YAML spec and print to stdout:

```bash
spec2md spec.yaml
```

Convert a JSON spec and write to a file:

```bash
spec2md -o output.md spec.json
```

## Input Format

`spec2md` accepts JSON or YAML files with the following top-level fields:

| Field         | Description                       |
| ------------- | --------------------------------- |
| `title`       | Title of the specification        |
| `version`     | Version string                    |
| `description` | Short description of the spec     |

## Development

Run tests:

```bash
go test ./...
```

Build:

```bash
go build -o spec2md .
```
