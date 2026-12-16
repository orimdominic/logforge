# logforge

A CLI tool that ingests multi-GB structured log streams and prints aggregated counts,
status histograms, latency percentiles and top-N offenders with flat memory - basically,
a **streaming log aggregator**.

## Usage

`logforge [flags] [file ...]`

For example:

```bash
logforge -format json -status 401,403 -o result.json orders.service.log auth.service.log
```

| flag                                 | what it does                                                     | default              |
| ------------------------------------ | ---------------------------------------------------------------- | -------------------- |
| `-format json` or `-format table`    | the shape of the report                                          | table                |
| `-severity DEBUG,INFO,...`           | use only lines with these severities                             | all                  |
| `-from`, `-to` (RFC3339)             | use lines at or after `-from`, and before `-to`                  | no limit             |
| `-status 200,502` or `-status 5xx`   | use only these status codes, or a class like `5xx`               | all                  |
| `-field key=value`                   | use only lines with this pair. Repeatable. All pairs must match. | none                 |
| `-min-latency ms`, `-max-latency ms` | use only lines in this latency range                             | no limit             |
| `-top N` + `-key field`              | rank N most common values of a field. `-top` requires `-key`.    | none                 |
| `-bucket-edges 1,5,10,...`           | custom latency bucket edges, as a comma list                     | `DefaultBucketEdges` |
| `-invalid-out path`                  | write every invalid line, unchanged, to this sidecar file        | none                 |
| `-o path`                            | write the report to this file instead of stdout                  | stdout               |

**`DefaultBucketEdges`**: [1, 5, 10, 25, 50, 100, 250, 500, 1000, +Inf]

## Local Development

Generate logs:

```
make genlog ARGS="-out gen.log -seed 1 -records 10 -invalid-every 2 -blank-every 2"
```

Run aggregation:

```
make run ARGS="..."
```

## Benchmarks

Benchmarks ran on linux/amd64, Intel i7-11370H. Max RSS means the largest
amount of memory the operating system recorded for one run, in kilobytes.
Determinism means the same input bytes give the same output bytes on every run.

Run with: `go test -bench . -benchmem ./...`

| function               | ns/op | B/op | allocs/op | ceiling      |
| ---------------------- | ----- | ---- | --------- | ------------ |
| BenchmarkAggregatorAdd | 52.60 | 0    | 0         | 4 allocs/op  |
| BenchmarkParseLine     | 2549  | 864  | 13        | 30 allocs/op |

### Flat memory

| input | bytes      | elapsed | max RSS |
| ----- | ---------- | ------- | ------- |
| small | 122077815  | 0:02.78 | 9404 kB |
| large | 1073741932 | 0:25.13 | 9428 kB |

The two RSS values differ by only 24 kB, so, memory does not grow with the size of
the input.

Small run:

```bash
go build -o /tmp/genlog ./cmd/genlog
go build -o /tmp/logforge ./cmd/logforge
/tmp/genlog -bytes 1073741824 -out /tmp/big.log
wc -c /tmp/big.log
```

Large run:

```bash
/tmp/genlog -records 20000000 -bytes 1073741824 -out /tmp/big.log
wc -c /tmp/big.log
/usr/bin/time -v /tmp/logforge -format json /tmp/big.log > /tmp/report.json 2> /tmp/time.txt
grep -E "Command being timed|Maximum resident set size|Elapsed|Exit status" /tmp/time.txt
wc -c /tmp/report.json /tmp/big.log
```

### Determinism

```bash
/tmp/logforge -format json -top 3 -key ip /tmp/big.log > /tmp/run1.json
/tmp/logforge -format json -top 3 -key ip /tmp/big.log > /tmp/run2.json
cmp /tmp/run1.json /tmp/run2.json
```

`cmp` prints nothing and exits 0, so the two reports are byte-identical.
This proves report determinism. Generator determinism is covered by
`TestDeterminism` in [generator_test.go](/cmd/genlog/generator_test.go).

## Notes

- Memory grows with the number of distinct tracked values, not with the number
  of lines; a field like user with millions of distinct values can therefore
  grow the report.
