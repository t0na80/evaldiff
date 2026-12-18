# evaldiff

Compares two evaluation run exports and flags cases whose score dropped by more than a fixed margin. Inputs are JSON objects with a `cases` array; each case has `id` and `score`.

The comparison reports missing cases, per-case deltas, and a regression count. The default threshold is 0.02.

```sh
go run . base.json new.json --threshold 0.02
```

`--json` emits the report as JSON; `--fail-on-regression` exits non-zero when any case regressed.

Run the tests with `go test ./...`.
