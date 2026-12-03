// ppgen generates passphrases from 58,108 common English words.
package main

import (
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// maxWords keeps a typo from allocating gigabytes; 1000 words are ~15,800 bits
const maxWords = 1000

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ppgen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: ppgen [flags] [N]\n\nGenerates a passphrase of N words (default 5).\n\nFlags:\n")
		fs.PrintDefaults()
	}
	var (
		num         int
		sep         string
		quiet, dump bool
		showVersion bool
	)
	fs.IntVar(&num, "n", 5, "number of words")
	fs.StringVar(&sep, "s", "-", "separator between the words")
	fs.StringVar(&sep, "sep", "-", "separator between the words")
	fs.BoolVar(&quiet, "q", false, "don't print the entropy to stderr")
	fs.BoolVar(&dump, "dump", false, "print the word list, one word per line")
	fs.BoolVar(&showVersion, "version", false, "show the version")
	fs.BoolVar(&showVersion, "V", false, "show the version")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	switch {
	case showVersion:
		fmt.Fprintln(stdout, "ppgen", version)
		return 0
	case dump:
		if _, err := words.WriteTo(stdout); err != nil {
			fmt.Fprintln(stderr, "ppgen:", err)
			return 1
		}
		return 0
	}

	nSet := false
	fs.Visit(func(f *flag.Flag) { nSet = nSet || f.Name == "n" })
	switch fs.NArg() {
	case 0:
	case 1:
		if nSet {
			fmt.Fprintln(stderr, "ppgen: give the number of words either with -n or as argument, not both")
			return 2
		}
		n, err := strconv.Atoi(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "ppgen: invalid number of words %q\n", fs.Arg(0))
			return 2
		}
		num = n
	default:
		fs.Usage()
		return 2
	}
	if num < 1 || num > maxWords {
		fmt.Fprintf(stderr, "ppgen: number of words must be between 1 and %d, got %d\n", maxWords, num)
		return 2
	}
	// The words are a-z only: a separator without those letters keeps every phrase
	// uniquely splittable, so the printed entropy is the real one
	if sep == "" || strings.ContainsFunc(sep, func(r rune) bool { return r >= 'a' && r <= 'z' }) {
		fmt.Fprintf(stderr, "ppgen: separator %q must not be empty or contain a-z\n", sep)
		return 2
	}

	phrase, err := generate(rand.Reader, num, sep)
	if err != nil {
		fmt.Fprintln(stderr, "ppgen:", err)
		return 1
	}
	if !quiet {
		fmt.Fprintf(stderr, "Password Entropy: 2^%.2f\n\n", entropy(num))
	}
	fmt.Fprintln(stdout, phrase)
	return 0
}

// generate picks each word uniformly; rand.Int rejects samples instead of
// reducing them modulo the list length, so there is no bias.
func generate(r io.Reader, num int, sep string) (string, error) {
	max := big.NewInt(int64(words.Len()))
	parts := make([]string, num)
	for i := range parts {
		n, err := rand.Int(r, max)
		if err != nil {
			return "", fmt.Errorf("reading random numbers: %w", err)
		}
		parts[i] = words.Word(int(n.Int64()))
	}
	return strings.Join(parts, sep), nil
}

func entropy(num int) float64 {
	return float64(num) * math.Log2(float64(words.Len()))
}
