# ppgen
Passphrase generator: picks words uniformly at random from 58,108 common
English words and joins them with `-`.

```sh
$ ppgen 5
Password Entropy: 2^79.13

placards-recursively-hurrying-folk-checkers
```

Every word adds log2(58108) ≈ 15.83 bits of entropy:

| words | entropy |
|------:|--------:|
| 3 | 47.5 bits |
| 4 | 63.3 bits |
| 5 | 79.1 bits |
| 6 | 95.0 bits |

## Installation:
use either of those options

### Release binaries:
Binaries for Linux, macOS and Windows (amd64 and arm64) are available on the
[releases page](https://github.com/mgit-at/ppgen/releases).

### Debian package:
Download the `.deb` for your architecture from the
[releases page](https://github.com/mgit-at/ppgen/releases) and install it:
```sh
$ sudo dpkg -i ppgen_*_linux_amd64.deb
```
### mise:
```sh
$ mise use -g github:mgit-at/ppgen
```
### Go:
```sh
$ go install github.com/mgit-at/ppgen@latest
```

### Verifying a release
Every release artifact has a signed build provenance attestation: it proves the
file was built by this repository's release workflow from the tagged commit.
```sh
$ gh attestation verify ppgen_1.0.0_linux_amd64.tar.gz -R mgit-at/ppgen
```

## Usage:
```sh
usage: ppgen [flags] [N]

Generates a passphrase of N words (default 5).

Flags:
      --dump[=true|false]      print the word list, one word per line
  -q, --quiet[=true|false]     don't print the entropy to stderr
  -s, --sep string             separator between the words (default "-")
  -V, --version[=true|false]   show the version
  -n, --words int              number of words (default 5)
```
The separator must not be empty or contain a-z, so every phrase splits back into
its words and the printed entropy holds; at most 1000 words.

The entropy line goes to stderr, so `pw=$(ppgen 5)` captures only the passphrase; `-q` just keeps the terminal quiet.

## Word list
The list is front coded in `words.bin` and compiled into the binary. Words are
sorted and stored in blocks of 16: the first word of a block in full, each
following word as the length of the prefix it shares with its predecessor plus
the rest of the word. An offset table points to each block, so picking word i
means jumping to block i/16 and decoding at most 15 words; the list is never
unpacked as a whole. 543 KB of text become 292 KB.

Being binary also keeps the 58,108 words out of every grep of the repo
(ripgrep skips binary files). To change the list:
```sh
$ go run . --dump > words.txt   # edit words.txt, keep it out of git
$ go run ./internal/gen < words.txt > words.bin
$ go test ./...
```

## Development:
```sh
$ go test ./...    # unit tests, including the whole word list
$ go test -bench . # benchmarks
```

### Release:
1. tag and push: `git tag -a v1.2.3 -m v1.2.3 && git push origin v1.2.3`
2. the release workflow builds binaries, debian packages and checksums with
   GoReleaser, attests them and creates a draft release on GitHub
3. review and publish the draft release

To build the release artifacts locally: `goreleaser release --snapshot --clean`
