`flush_wal`
=========

A tool to turn a prometheus WAL into a chunk.

Why?
* A WAL can sometimes be larger than the resulting chunk, so this can save space when preserving data.
* If data is newer than 2 hours, then it will only exist in WAL.

# Build

```
make build
```

Build for linux, if you machine is not linux:

```
make build-linux
```

# Run:
```
./flush_wal <input_dir> <output_dir>
```

* `<input_dir>` is the directory that contains a `wal/`
* `<output_dir>` is a directory to place the chunks
* Both can be `.`

# Invalid checksums in your WAL?
This is the reason for the prometheus replace.
It expects [this branch](https://github.com/afcollins/prometheus/tree/hack/skip-checksum-verification), rebased on a newer prometheus from the original by [machine424](https://github.com/prometheus/prometheus/commit/641689f88a92fe5ce0ac208da2f5b4a93fbd264d).

# Credits
This tool was started from a [Stack Overflow post](https://stackoverflow.com/a/77197034) and has proved incredibly useful.
All credit is due to that post, and thus it is licensed under Apache 2.0
