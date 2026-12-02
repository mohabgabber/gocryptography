package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = `Go Cryptography
  gocryptography caesar encode --shift 3 --text "Attack at dawn!"
  gocryptography vigenere decode --key LEMON --text LXFOPVEFRNHR
  gocryptography web [--addr 127.0.0.1:8766]

Use stdin when --text is omitted. The original -csr and -vgr flags still
accept the legacy printable alphabet. These classical ciphers are for learning.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" || args[0] == "-help" {
		fmt.Fprint(stdout, usage)
		return 0
	}
	var err error
	switch args[0] {
	case "web":
		err = serveWeb(args[1:], stderr)
	case "caesar", "vigenere":
		var out result
		out, err = runCipher(args, stdin, stderr)
		if err == nil {
			_, err = fmt.Fprintln(stdout, out.Text)
		}
	default:
		var out string
		out, err = runLegacy(args, stderr)
		if err == nil {
			_, err = fmt.Fprintln(stdout, out)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func runCipher(args []string, stdin io.Reader, stderr io.Writer) (result, error) {
	if len(args) < 2 {
		return result{}, fmt.Errorf("choose encode or decode")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(stderr)
	req := request{Method: args[0], Operation: args[1]}
	flags.IntVar(&req.Shift, "shift", 3, "Caesar letter shift")
	flags.StringVar(&req.Key, "key", "", "Vigenère key")
	flags.StringVar(&req.Text, "text", "", "message (stdin when omitted)")
	if err := flags.Parse(args[2:]); err != nil {
		return result{}, err
	}
	if flags.NArg() != 0 {
		return result{}, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	textProvided := false
	flags.Visit(func(f *flag.Flag) { textProvided = textProvided || f.Name == "text" })
	if !textProvided {
		raw, err := io.ReadAll(io.LimitReader(stdin, maxTextBytes+1))
		if err != nil {
			return result{}, err
		}
		req.Text = string(raw)
	}
	return transform(req, false)
}

func runLegacy(args []string, stderr io.Writer) (string, error) {
	flags := flag.NewFlagSet("legacy", flag.ContinueOnError)
	flags.SetOutput(stderr)
	text := flags.String("m", "", "message")
	key := flags.String("k", "", "Vigenère key")
	c := flags.Bool("csr", false, "Caesar cipher")
	v := flags.Bool("vgr", false, "Vigenère cipher")
	e := flags.Bool("e", false, "encode")
	d := flags.Bool("d", false, "decode")
	if err := flags.Parse(args); err != nil {
		return "", err
	}
	if *c == *v || *e == *d || flags.NArg() != 0 {
		return "", fmt.Errorf("choose one cipher and one operation; run --help for examples")
	}
	if len(*text) > maxTextBytes {
		return "", fmt.Errorf("message exceeds %d bytes", maxTextBytes)
	}
	if *c {
		return legacyCaesar(*text, *d), nil
	}
	return legacyVigenere(*text, *key, *d)
}
