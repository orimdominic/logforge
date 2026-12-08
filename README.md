# logforge

A CLI tool that ingests multi-GB structured log streams and prints aggregated counts, status histograms, latency percentiles and top-N offenders with flat memory - basically, a **streaming log aggregator**.

## Notes

- Memory grows with the number of distinct tracked values, not with the number
  of lines; a field like user with millions of distinct values can therefore
  grow the report.

