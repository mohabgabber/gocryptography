# Go Cryptography

A small Go CLI and browser lab for exploring the Caesar and Vigenère ciphers. Work through a message letter by letter, or use the CLI to reproduce an example.

## Quick start

The examples require Go 1.20 or later.

```sh
go run . caesar encode --shift 3 --text "Attack at dawn!"
go run . vigenere decode --key LEMON --text LXFOPVEFRNHR
go run . web
```

The first command prints `Dwwdfn dw gdzq!`. The second prints `ATTACKATDAWN`. Open [the local playground](http://127.0.0.1:8766) for the interactive trace.

## How it works

The named commands use the 26-letter English alphabet. They preserve letter case and leave spaces, punctuation, and other characters in place. The Vigenère key advances only when a letter is transformed. Omit `--text` to read the message from stdin. The previous `-csr`, `-vgr`, `-e`, `-d`, `-m`, and `-k` options remain available with the legacy printable alphabet.

The CLI and local playground share the same Go transformation functions. The playground listens on loopback. Caesar and Vigenère are historical teaching ciphers.

```sh
go test ./...
go vet ./...
go build .
```
