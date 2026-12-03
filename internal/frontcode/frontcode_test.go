package frontcode

import (
	"bytes"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	// enough words for several blocks, a partial last block and shared prefixes
	var words []string
	for _, a := range []string{"a", "ab", "abc", "b", "ba", "bab", "c"} {
		for _, b := range []string{"", "x", "xy", "xyz", "y"} {
			words = append(words, a+b)
		}
	}
	words = sortedUnique(words)
	enc, err := Encode(words)
	if err != nil {
		t.Fatal(err)
	}
	l, err := New(enc)
	if err != nil {
		t.Fatal(err)
	}
	if l.Len() != len(words) {
		t.Fatalf("Len() = %d, want %d", l.Len(), len(words))
	}
	for i, w := range words {
		if got := l.Word(i); got != w {
			t.Errorf("Word(%d) = %q, want %q", i, got, w)
		}
	}
	var dump bytes.Buffer
	if _, err := l.WriteTo(&dump); err != nil {
		t.Fatal(err)
	}
	if want := strings.Join(words, "\n") + "\n"; dump.String() != want {
		t.Errorf("WriteTo = %q, want %q", dump.String(), want)
	}
}

func sortedUnique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, w := range in {
		if !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	// insertion sort keeps the test free of extra imports
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func TestEncodeRejects(t *testing.T) {
	for name, words := range map[string][]string{
		"unsorted":  {"b", "a"},
		"duplicate": {"a", "a"},
		"empty":     {""},
		"nul":       {"a\x00b"},
		"too long":  {strings.Repeat("a", MaxWordLen+1)},
	} {
		if _, err := Encode(words); err == nil {
			t.Errorf("%s: Encode(%q) succeeded", name, words)
		}
	}
}

func TestNewRejectsCorrupt(t *testing.T) {
	enc, err := Encode([]string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string][]byte{
		"short":     enc[:4],
		"truncated": enc[:9],
	} {
		if _, err := New(b); err == nil {
			t.Errorf("%s: New succeeded", name)
		}
	}
}
