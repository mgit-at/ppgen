package main

import (
	"bytes"
	"crypto/rand"
	"math"
	"regexp"
	"strings"
	"testing"

	"github.com/mgit-at/ppgen/internal/frontcode"
)

const wantWords = 58108

func dumpWords(t testing.TB) []string {
	t.Helper()
	var b bytes.Buffer
	if _, err := words.WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
}

func TestWordList(t *testing.T) {
	list := dumpWords(t)
	if len(list) != wantWords || words.Len() != wantWords {
		t.Fatalf("got %d words (Len %d), want %d", len(list), words.Len(), wantWords)
	}
	valid := regexp.MustCompile(`^[a-z]+$`)
	for i, w := range list {
		if !valid.MatchString(w) {
			t.Errorf("word %d %q is not lowercase a-z", i, w)
		}
		if i > 0 && w <= list[i-1] {
			t.Errorf("word %d %q is not sorted after %q", i, w, list[i-1])
		}
		if got := words.Word(i); got != w {
			t.Errorf("Word(%d) = %q, dump has %q", i, got, w)
		}
	}
	// the embedded blob is exactly what the generator makes from the dump
	enc, err := frontcode.Encode(list)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(enc, wordsBin) {
		t.Error("re-encoding the dumped list does not reproduce words.bin")
	}
}

func TestRun(t *testing.T) {
	phrase := regexp.MustCompile(`^[a-z]+(-[a-z]+){4}\n$`)
	for _, tc := range []struct {
		name     string
		args     []string
		code     int
		stdout   *regexp.Regexp
		stderrIn string
	}{
		{"default", nil, 0, phrase, "Password Entropy: 2^79.13"},
		{"positional", []string{"5"}, 0, phrase, "2^79.13"},
		{"flag", []string{"-n", "5"}, 0, phrase, ""},
		{"separator", []string{"-q", "-s", " ", "4"}, 0, regexp.MustCompile(`^[a-z]+( [a-z]+){3}\n$`), ""},
		{"long separator", []string{"-q", "--sep", ".", "2"}, 0, regexp.MustCompile(`^[a-z]+\.[a-z]+\n$`), ""},
		{"one word", []string{"-q", "1"}, 0, regexp.MustCompile(`^[a-z]+\n$`), ""},
		{"max words", []string{"-q", "1000"}, 0, regexp.MustCompile(`^[a-z]+(-[a-z]+){999}\n$`), ""},
		{"zero", []string{"0"}, 2, regexp.MustCompile(`^$`), "between 1 and 1000"},
		{"flag zero", []string{"-n", "0"}, 2, regexp.MustCompile(`^$`), "between 1 and 1000"},
		{"not a number", []string{"x"}, 2, regexp.MustCompile(`^$`), "invalid number"},
		{"both", []string{"-n", "2", "3"}, 2, regexp.MustCompile(`^$`), "not both"},
		{"too many", []string{"1001"}, 2, regexp.MustCompile(`^$`), "between 1 and 1000"},
		{"empty separator", []string{"-s", ""}, 2, regexp.MustCompile(`^$`), "must not be empty"},
		{"letter separator", []string{"-s", "x"}, 2, regexp.MustCompile(`^$`), "must not be empty or contain a-z"},
		{"separator a", []string{"-s", "a"}, 2, regexp.MustCompile(`^$`), "must not be empty or contain a-z"},
		{"separator z", []string{"-s", "z"}, 2, regexp.MustCompile(`^$`), "must not be empty or contain a-z"},
		{"separator below a", []string{"-q", "-s", "`", "2"}, 0, regexp.MustCompile("^[a-z]+`[a-z]+\n$"), ""},
		{"separator above z", []string{"-q", "-s", "{", "2"}, 0, regexp.MustCompile(`^[a-z]+\{[a-z]+\n$`), ""},
		{"capital separator", []string{"-q", "-s", "X", "2"}, 0, regexp.MustCompile(`^[a-z]+X[a-z]+\n$`), ""},
		{"two args", []string{"1", "2"}, 2, regexp.MustCompile(`^$`), "usage"},
		{"unknown flag", []string{"-x"}, 2, regexp.MustCompile(`^$`), "unknown shorthand flag"},
		{"version", []string{"--version"}, 0, regexp.MustCompile(`^ppgen dev\n$`), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tc.args, &stdout, &stderr); code != tc.code {
				t.Fatalf("exit code %d, want %d (stderr %q)", code, tc.code, stderr.String())
			}
			if !tc.stdout.MatchString(stdout.String()) {
				t.Errorf("stdout %q does not match %s", stdout.String(), tc.stdout)
			}
			if !strings.Contains(stderr.String(), tc.stderrIn) {
				t.Errorf("stderr %q does not contain %q", stderr.String(), tc.stderrIn)
			}
		})
	}
}

func TestQuiet(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-q", "5"}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Errorf("exit code %d, stderr %q; want 0 and nothing", code, stderr.String())
	}
}

// FuzzSeparator checks the property the separator rule exists for: every
// accepted separator splits the phrase back into the words it was made of.
func FuzzSeparator(f *testing.F) {
	for _, sep := range []string{"-", " ", "", "a", "z", " and ", "`", "{", "X", "--", "é", "\n"} {
		f.Add(sep)
	}
	inList := map[string]bool{}
	for _, w := range dumpWords(f) {
		inList[w] = true
	}
	f.Fuzz(func(t *testing.T, sep string) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-q", "--sep=" + sep, "3"}, &stdout, &stderr)
		valid := sep != "" && !strings.ContainsAny(sep, "abcdefghijklmnopqrstuvwxyz")
		if !valid {
			if code != 2 {
				t.Fatalf("separator %q: exit code %d, want 2", sep, code)
			}
			return
		}
		if code != 0 {
			t.Fatalf("separator %q: exit code %d, want 0 (stderr %q)", sep, code, stderr.String())
		}
		parts := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), sep)
		if len(parts) != 3 {
			t.Fatalf("separator %q: phrase %q splits into %d parts, want 3", sep, stdout.String(), len(parts))
		}
		for _, w := range parts {
			if !inList[w] {
				t.Fatalf("separator %q: part %q of %q is not in the word list", sep, w, stdout.String())
			}
		}
	})
}

func TestEntropy(t *testing.T) {
	if got, want := entropy(5), 5*math.Log2(wantWords); math.Abs(got-want) > 1e-9 {
		t.Errorf("entropy(5) = %f, want %f", got, want)
	}
}

// TestGenerateRange feeds generate fixed random bytes to show that both ends
// of the list are reachable and that out of range values are drawn again
// instead of wrapped. It relies on rand.Int reading two bytes per try for
// 58,108 words; if a Go release changes that, this test fails, not passes.
func TestGenerateRange(t *testing.T) {
	r := bytes.NewReader([]byte{
		0xe2, 0xfc, // 58108, one past the last word: rejected
		0x00, 0x00, // 0
		0xe2, 0xfb, // 58107
	})
	got, err := generate(r, 2, " ")
	if err != nil {
		t.Fatal(err)
	}
	if want := words.Word(0) + " " + words.Word(wantWords-1); got != want {
		t.Errorf("generate = %q, want %q", got, want)
	}
	if r.Len() != 0 {
		t.Errorf("%d random bytes left unread", r.Len())
	}
}

// TestUniform is a sanity check, not a statistical proof: words are spread over
// 16 equal ranges of the list within a generous margin.
func TestUniform(t *testing.T) {
	const draws, buckets = 64000, 16
	index := map[string]int{}
	for i, w := range dumpWords(t) {
		index[w] = i
	}
	var counts [buckets]int
	phrase, err := generate(rand.Reader, draws, " ")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range strings.Fields(phrase) {
		i, ok := index[w]
		if !ok {
			t.Fatalf("generated word %q is not in the word list", w)
		}
		counts[i*buckets/wantWords]++
	}
	for b, c := range counts {
		if want := draws / buckets; c < want*9/10 || c > want*11/10 {
			t.Errorf("bucket %d got %d words, want about %d", b, c, want)
		}
	}
}

func BenchmarkGenerate5(b *testing.B) {
	for b.Loop() {
		if _, err := generate(rand.Reader, 5, "-"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWord(b *testing.B) {
	i := 0
	for b.Loop() {
		_ = words.Word(i)
		i = (i + 7919) % wantWords
	}
}
