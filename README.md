# roman-convert

A small Go command line tool that converts between integers and Roman
numerals. Only canonical numerals are accepted on the way in, so `IIII` and
`VX` are reported as errors instead of being quietly repaired.

## What it covers

- Integer to numeral for the range 1..3999.
- Numeral to integer, case-insensitive, returning the plain value.
- Rejection of empty input, unknown symbols, and non-canonical orderings.
- Usage errors on stderr with a non-zero exit status.

## Usage

```sh
go run . 1987 --to roman
# MCMLXXXVII

go run . MCMLXXXVII --to int
# 1987
```

`--to` selects the output format and defaults to `roman`. The value can appear
before or after the flag.

## Edge cases

- `0` and `4000` fall outside the supported range and exit with status 1.
- `roman IIII --to int` fails because the numeral is not canonical.
- Mixed case input such as `mcmlxxxvii` is accepted.
- `--help` prints usage on stdout and exits with status 0.

## Exit codes

- `0` conversion succeeded or help was printed.
- `1` the value could not be converted.
- `2` the arguments themselves were malformed.

## Tests

```sh
go test ./...
```

Table tests cover the conversion table, the range boundaries, and each
rejection path.
