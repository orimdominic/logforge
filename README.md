# logforge

A CLI tool that ingests JSON, key/value and common log format logs and prints
aggregated counts, status histograms, latency percentiles and top-N offenders
with flat memory. It's basically a **streaming log aggregator**.

## Usage

<p>
  <img src="./assets/demo.gif" width="800" alt="logforge demo"/>
</p>

`logforge [flags] [file ...]`

For example:

```bash
logforge -key user -top 3 order.log user.log
```

Result:

```text
lines              total=9        invalid=1      blank=1
levels             DEBUG=1        INFO=3         WARN=2    ERROR=3
latencies(ms)      sum=4033.80    min=0.90       max=2105.30
percentiles        p50=37.50      p90=1000.00    p99=1000.00
status             200(3) 201(1) 404(1) 429(1) 500(1) 502(1)
                   503(1)
buckets            1.00(1) 5.00(0) 10.00(1) 25.00(2) 50.00(1)
                   100.00(1) 250.00(0) 500.00(1) 1000.00(0) +Inf(2)

tracked(user)      usr_1029(2)    usr_5512(1)
                   usr_8841(2)
offenders(user)    usr_1029(2)    usr_8841(2)
                   usr_5512(1)
```

For help, run `logforge -h`

| flag                                         | what it does                                                     | default              |
| -------------------------------------------- | ---------------------------------------------------------------- | -------------------- |
| `-decode` (kv\|clf\|json\|auto)              | indicates the log type                                           | kv                   |
| `-format` (table\|json)                      | the shape of the report                                          | table                |
| `-severity` (DEBUG\|INFO\|json\|WARN\|ERROR) | use only lines with these severities. Accepts multpile values.   | all                  |
| `-from`, `-to` (RFC3339)                     | use lines at or after `-from`, and before `-to`                  | no limit             |
| `-status 200,502` or `-status 5xx`           | use only these status codes, or a class like `5xx`               | all                  |
| `-field key=value`                           | use only lines with this pair. Repeatable. All pairs must match. | none                 |
| `-min-latency ms`, `-max-latency ms`         | use only lines in this latency range                             | no limit             |
| `-top N` + `-key field`                      | rank N most common values of a field. `-top` requires `-key`.    | none                 |
| `-max-tracked N`                             | most distinct values kept per tracked or offender field          | `1000000`            |
| `-bucket-edges 1,5,10,...`                   | custom latency bucket edges, as a comma list                     | `DefaultBucketEdges` |
| `-invalid-out path`                          | write every invalid line, unchanged, to this sidecar file        | none                 |
| `-o path`                                    | write the report to this file instead of stdout                  | stdout               |

**`DefaultBucketEdges`**: [1, 5, 10, 25, 50, 100, 250, 500, 1000, +Inf]

<!-- ## Installation -->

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

Run with: `make bench`

| function               | ns/op | B/op | allocs/op | ceiling      |
| ---------------------- | ----- | ---- | --------- | ------------ |
| BenchmarkAggregatorAdd | 63.53 | 0    | 0         | 4 allocs/op  |
| BenchmarkKVDecode      | 1768  | 560  | 9         |              |
| BenchmarkJSONDecode    | 4075  | 1136 | 33        |              |
| BenchmarkCLFDecode     | 1750  | 608  | 7         |              |

### Flat memory

| input | bytes      | elapsed | max RSS |
| ----- | ---------- | ------- | ------- |
| small | 122077815  | 0:02.78 | 9404 kB |
| small | 150000091  | 0:03.96 | 9372 kB |
| large | 1073741932 | 0:25.13 | 9428 kB |

The three RSS values are within 56 kB of each other, so memory does not grow
with the size of the input. The difference is less than 1%.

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

- common log format always returns LevelInfo
- Memory does not grow with the number of lines. It grows with the number of
  distinct values in a tracked field, up to the cap below.
- Maximum acceptable line size is 64 KiB; anything larger ends the run with exit 1.

### Bounded tracking

- Each tracked field and each offender field keeps at most `-max-tracked`
  distinct values. The default is `1000000`.
- Past the cap, a new value stops the run and the program exits with an error and
  no report.
- The cap is per tracked table. A field used as both `-key` (tracked) and `-top`
  (offender) counts against it once in each table.
- The cap exists because without it the kernel kills the process when memory
  runs out. On a 16 GB machine that is roughly 40 to 80 million distinct
  values. T

### Hostile inputs

- A 10 MB single line errors with `bufio.Scanner: token too long`. Max allowed
  line size is 10 MB
