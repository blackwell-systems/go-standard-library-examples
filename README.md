# The Go Standard Library: Examples

<p align="center">
  <img src="assets/book-cover.jpg" alt="The Go Standard Library: A Practical Reference for Idiomatic Go Programming, by Dayna Blackwell" width="260">
</p>

Official companion code for *The Go Standard Library: A Practical Reference for Idiomatic Go Programming*, by Dayna Blackwell.

The Go gopher was designed by Renée French and is licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Cover artwork is adapted from that character.

The examples retain the book's topic directories, complete runnable programs, focused tests, expected output and supporting synthetic fixtures. The book manuscript, private editorial records and production infrastructure are not included.

## Getting started

Install Go 1.27.4, the reference toolchain for this edition.

```bash
git clone https://github.com/blackwell-systems/go-standard-library-examples.git
cd go-standard-library-examples
go version
go run ./examples/io/readall
go test ./examples/...
```

Some examples exercise version-specific or platform-specific APIs. The test suite demonstrates its actual executed cases.

## Browse examples

This snapshot contains 495 example groups across 44 topic directories. [examples.json](examples.json) provides exact run/test arguments and expected output paths. [EXAMPLES.sha256](EXAMPLES.sha256) records the exported file checksums.

- [archives](examples/archives/)
- [big-numbers](examples/big-numbers/)
- [binary-text-encoding](examples/binary-text-encoding/)
- [bufio](examples/bufio/)
- [certificates](examples/certificates/)
- [cli-process](examples/cli-process/)
- [collections](examples/collections/)
- [compression](examples/compression/)
- [concurrent-systems](examples/concurrent-systems/)
- [context](examples/context/)
- [crypto-keys](examples/crypto-keys/)
- [crypto-primitives](examples/crypto-primitives/)
- [filesystems](examples/filesystems/)
- [format-convert](examples/format-convert/)
- [foundations](examples/foundations/)
- [go-analysis](examples/go-analysis/)
- [go-docs](examples/go-docs/)
- [go-syntax](examples/go-syntax/)
- [hash](examples/hash/)
- [http](examples/http/)
- [identity](examples/identity/)
- [image-formats](examples/image-formats/)
- [images](examples/images/)
- [io](examples/io/)
- [json](examples/json/)
- [logging](examples/logging/)
- [mail-mime](examples/mail-mime/)
- [math](examples/math/)
- [network](examples/network/)
- [observability](examples/observability/)
- [patterns](examples/patterns/)
- [random](examples/random/)
- [runtime](examples/runtime/)
- [sql](examples/sql/)
- [streaming](examples/streaming/)
- [strings](examples/strings/)
- [strings-bytes](examples/strings-bytes/)
- [structured-data](examples/structured-data/)
- [sync](examples/sync/)
- [templates](examples/templates/)
- [testing](examples/testing/)
- [text-tools](examples/text-tools/)
- [time](examples/time/)
- [unicode](examples/unicode/)

## Author

Dayna Blackwell · Blackwell Systems

## License

Copyright © 2026 Dayna Blackwell. The example code is licensed under the [Apache License 2.0](LICENSE). The book's text and figures are not covered by this license. The cover image is not covered by it either.
