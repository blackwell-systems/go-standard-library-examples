# The Go Standard Library — Examples

<p align="center">
  <img src="assets/book-cover.jpg" alt="The Go Standard Library: A Practical Reference for Idiomatic Go Programming, by Dayna Blackwell" width="260">
</p>

Official companion code for *The Go Standard Library: A Practical Reference for Idiomatic Go Programming*, by Dayna Blackwell.

The Go gopher was designed by Renée French and is licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Cover artwork is adapted from that character.

This repository is being prepared for the book's single-volume edition. Its purpose is to make the book's runnable Go examples, educational tests and expected outputs easy to explore independently of the manuscript.

## Requirements

- Go 1.27.4 (the book's reference toolchain)
- Git

## Getting started

```bash
git clone https://github.com/blackwell-systems/go-standard-library-examples.git
cd go-standard-library-examples
go version
go run ./examples/io/readall
go test ./examples/io/readall
```

The first example reads a stream to completion using `io.ReadAll`. Its expected output is in [stdout.txt](examples/io/readall/stdout.txt).

## Organization

Examples retain their chapter/topic directories under `examples/`. Runnable programs use `main.go`; focused tests use `*_test.go`; expected outputs and synthetic fixtures accompany the code when needed.

Once the complete companion snapshot has been imported, the chapter navigation and example catalog will be available here. This initial setup contains a starter example only.

## Verification and editions

Use the edition-specific Go version to reproduce the book's examples. Some examples exercise version-specific or platform-specific APIs. Tests establish their documented cases, not guarantees beyond them.

Edition-specific snapshots will be tagged after verification. The book manuscript, editorial reviews and production tooling are not part of this repository.

## Author

Dayna Blackwell · Blackwell Systems

Copyright © 2026 Dayna Blackwell. A code reuse license will be specified separately.
