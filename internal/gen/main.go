// Command gen front codes a word list read from stdin, one word per line, for
// words.bin: go run ./internal/gen < words.txt > words.bin
package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"

	"github.com/mgit-at/ppgen/internal/frontcode"
)

// Passphrases are joined with a separator, so words must not contain one.
var validWord = regexp.MustCompile(`^[a-z]+$`)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run() error {
	var words []string
	s := bufio.NewScanner(os.Stdin)
	for line := 1; s.Scan(); line++ {
		w := s.Text()
		if !validWord.MatchString(w) {
			return fmt.Errorf("line %d: %q is not a lowercase a-z word", line, w)
		}
		words = append(words, w)
	}
	if err := s.Err(); err != nil {
		return err
	}
	b, err := frontcode.Encode(words)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(b)
	return err
}
