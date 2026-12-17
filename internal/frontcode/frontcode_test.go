package frontcode

import (
	"bytes"
	"encoding/binary"
	"fmt"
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
	checkRoundTrip(t, sortedUnique(words))
}

// TestBlockSizes covers the lengths where the block count changes.
func TestBlockSizes(t *testing.T) {
	for _, n := range []int{0, 1, BlockSize - 1, BlockSize, BlockSize + 1} {
		checkRoundTrip(t, numbered(n))
	}
}

func numbered(n int) []string {
	words := make([]string, n)
	for i := range words {
		words[i] = fmt.Sprintf("w%03d", i)
	}
	return words
}

func TestWordOutOfRange(t *testing.T) {
	l, err := New(mustEncode(t, []string{"a", "b"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{-1, l.Len()} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Word(%d) did not panic", i)
				}
			}()
			l.Word(i)
		}()
	}
}

func mustEncode(t *testing.T, words []string) []byte {
	t.Helper()
	enc, err := Encode(words)
	if err != nil {
		t.Fatal(err)
	}
	return enc
}

func TestMaxWordLen(t *testing.T) {
	long := strings.Repeat("a", MaxWordLen)
	checkRoundTrip(t, []string{long[:MaxWordLen-1], long})
}

// FuzzRoundTrip encodes the newline separated words of the input, minus those
// Encode rejects, and checks that both decoders return them unchanged.
func FuzzRoundTrip(f *testing.F) {
	f.Add("a\nab\nabc\nb")
	f.Add(strings.Repeat("a", MaxWordLen-1) + "\n" + strings.Repeat("a", MaxWordLen))
	f.Add("a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\nl\nm\nn\no\np\npa\npab")
	f.Fuzz(func(t *testing.T, s string) {
		var words []string
		for _, w := range strings.Split(s, "\n") {
			if w != "" && len(w) <= MaxWordLen && !strings.Contains(w, "\x00") {
				words = append(words, w)
			}
		}
		checkRoundTrip(t, sortedUnique(words))
	})
}

func checkRoundTrip(t *testing.T, words []string) {
	t.Helper()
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
	n, err := l.WriteTo(&dump)
	if err != nil {
		t.Fatal(err)
	}
	if n != int64(dump.Len()) {
		t.Errorf("WriteTo returned %d bytes, wrote %d", n, dump.Len())
	}
	var want strings.Builder
	for _, w := range words {
		want.WriteString(w + "\n")
	}
	if dump.String() != want.String() {
		t.Errorf("WriteTo = %q, want %q", dump.String(), want.String())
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
		"nul first": {"\x00a"},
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
	// the single block starts at offset 0; pointing it at the end of the data leaves no word
	pastEnd := bytes.Clone(enc)
	twoBlocks := mustEncode(t, numbered(BlockSize+1))
	binary.LittleEndian.PutUint32(pastEnd[8:], uint32(len(enc)-12))
	for name, b := range map[string][]byte{
		"short":         enc[:4],
		"truncated":     enc[:9],
		"offset at end": pastEnd,
		// the header announces two blocks, but only the first offset is there
		"offset table cut off": twoBlocks[:12],
	} {
		if _, err := New(b); err == nil {
			t.Errorf("%s: New succeeded", name)
		}
	}
}
