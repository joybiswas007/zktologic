# zktologic

Convert raw ZKTeco attendance `.dat` files (exported manually via USB) into Logic HRM-compatible Excel (`.xlsx`) files for easy data synchronization.

## Features

- Converts a single `.dat` file or all `.dat` files in a directory
- Outputs an Excel (`.xlsx`) file next to each `.dat` file with the same base name
- Creates a formatted `Attendance` worksheet with `User ID`, `Punch Date`, and `Punch Time` columns
- Case-insensitive `.dat` extension handling
- Skips invalid/incomplete lines and logs errors without stopping batch conversion

## Installation

### One-command install (`go install`)

Requires latest version of [Go](https://go.dev/dl/) installed and your Go binary directory (`$GOPATH/bin`) in your `PATH`.

```bash
go install github.com/joybiswas007/zktologic@latest
```

> **Note:** Make sure the `module` line in `go.mod` matches the repository path (`github.com/joybiswas007/zktologic`).

### Run from source

```bash
git clone https://github.com/joybiswas007/zktologic.git
cd zktologic
go run . -input=<file.dat-or-directory>
```

## Usage

After installing with `go install`:

### Convert a single `.dat` file

```bash
zktologic -input=attlog.dat
```

### Convert all `.dat` files in a directory

```bash
zktologic -input=/path/to/dat-files
```

## Input & Output Format

- **Input:** Whitespace-separated ZKTeco `.dat` lines where the first 3 fields are:
  ```text
  <User ID> <Punch Date> <Punch Time> ...
  ```
- **Output:** `<filename>.xlsx` saved in the same location as the input file, containing an `Attendance` sheet with headers:

| User ID | Punch Date | Punch Time |
|---------|------------|------------|
| 101     | 2026-12-20 | 09:00:15   |

## Building Locally

```bash
go build -o zktologic .
```
