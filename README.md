# The Go Standard Library: Examples

<p align="center">
  <a href="https://golang-agents.com/books/#standard-library"><img src="https://raw.githubusercontent.com/blackwell-systems/go-standard-library-examples/main/assets/book-cover.jpg" alt="The Go Standard Library: A Practical Reference for Idiomatic Go Programming, by Dayna Blackwell" width="260"></a>
</p>

725 runnable Go example groups on the standard library: I/O, concurrency, JSON, HTTP, cryptography, files, testing and more. Each one shows a single behavior, including the ones that go wrong.

They come from [***The Go Standard Library: A Practical Reference for Idiomatic Go Programming***](https://golang-agents.com/books/#standard-library) by Dayna Blackwell. The book explains why each example behaves the way it does, what Go guarantees, and what it leaves to you.

**[Read the free sample](https://golang-agents.com/sample/the-go-standard-library-sample.pdf)** (two complete chapters, 143 pages) · **[Gumroad](https://blackwellsystems.gumroad.com/l/go-standard-library)** · **[Leanpub](https://leanpub.com/the-go-standard-library)**

## Getting started

The book uses Go 1.27.4.

```bash
git clone https://github.com/blackwell-systems/go-standard-library-examples.git
cd go-standard-library-examples
go run ./examples/io/readall
go test ./examples/...
```

Some examples need a particular Go version or operating system.

## Browse examples

The examples are in 44 topic directories, with their tests and expected output. [examples.json](examples.json) lists the command and the expected output of each one, and [EXAMPLES.sha256](EXAMPLES.sha256) the checksum of each file.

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

[Dayna Blackwell](https://github.com/blackwell-systems) · Blackwell Systems

## License

Copyright © 2026 Dayna Blackwell. The example code is licensed under the [Apache License 2.0](LICENSE). The book's text, figures and cover are not covered by this license.

The Go gopher was designed by Renée French and is licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The cover is adapted from that character.
