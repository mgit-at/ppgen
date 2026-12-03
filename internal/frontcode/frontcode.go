// Package frontcode stores a sorted word list front coded in blocks, so a single
// word can be read directly from the encoded data without decoding the whole list.
//
// Layout (all integers little endian uint32):
//
//	count | blocks | offset[blocks] | block data
//
// The first word of a block is stored in full, every following word as one byte
// with the length of the prefix it shares with its predecessor plus the rest of
// the word. Every word is terminated by a NUL byte.
package frontcode

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

// BlockSize trades size against lookup cost: a lookup decodes at most BlockSize-1 words.
const BlockSize = 16

// MaxWordLen keeps the prefix length in one byte.
const MaxWordLen = 255

// Encode front codes words, which must be sorted, unique, non-empty and NUL free.
func Encode(words []string) ([]byte, error) {
	blocks := (len(words) + BlockSize - 1) / BlockSize
	var data bytes.Buffer
	offsets := make([]uint32, 0, blocks)
	for i, w := range words {
		switch {
		case w == "":
			return nil, fmt.Errorf("word %d is empty", i)
		case len(w) > MaxWordLen:
			return nil, fmt.Errorf("word %d (%q) is longer than %d bytes", i, w, MaxWordLen)
		case bytes.IndexByte([]byte(w), 0) >= 0:
			return nil, fmt.Errorf("word %d contains a NUL byte", i)
		case i > 0 && w <= words[i-1]:
			return nil, fmt.Errorf("word %d (%q) is not sorted after %q or a duplicate", i, w, words[i-1])
		}
		if i%BlockSize == 0 {
			offsets = append(offsets, uint32(data.Len()))
			data.WriteString(w)
		} else {
			p := commonPrefix(words[i-1], w)
			data.WriteByte(byte(p))
			data.WriteString(w[p:])
		}
		data.WriteByte(0)
	}
	out := make([]byte, 8+4*blocks, 8+4*blocks+data.Len())
	binary.LittleEndian.PutUint32(out[0:], uint32(len(words)))
	binary.LittleEndian.PutUint32(out[4:], uint32(blocks))
	for b, o := range offsets {
		binary.LittleEndian.PutUint32(out[8+4*b:], o)
	}
	return append(out, data.Bytes()...), nil
}

func commonPrefix(a, b string) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

// List is a front coded word list.
type List struct {
	count   int
	offsets []byte
	data    []byte
}

// New checks the header and offset table of an encoded list.
func New(b []byte) (*List, error) {
	if len(b) < 8 {
		return nil, fmt.Errorf("frontcode: %d bytes is too short for the header", len(b))
	}
	count := int(binary.LittleEndian.Uint32(b[0:]))
	blocks := int(binary.LittleEndian.Uint32(b[4:]))
	if blocks != (count+BlockSize-1)/BlockSize || len(b) < 8+4*blocks {
		return nil, fmt.Errorf("frontcode: header (%d words, %d blocks) does not match %d bytes", count, blocks, len(b))
	}
	l := &List{count: count, offsets: b[8 : 8+4*blocks], data: b[8+4*blocks:]}
	for blk := range blocks {
		if int(l.offset(blk)) >= len(l.data) {
			return nil, fmt.Errorf("frontcode: offset of block %d is out of range", blk)
		}
	}
	return l, nil
}

// Len returns the number of words.
func (l *List) Len() int { return l.count }

func (l *List) offset(block int) uint32 {
	return binary.LittleEndian.Uint32(l.offsets[4*block:])
}

// Word returns word i; it panics if i is out of range, like a slice index.
func (l *List) Word(i int) string {
	if i < 0 || i >= l.count {
		panic(fmt.Sprintf("frontcode: index %d out of range [0,%d)", i, l.count))
	}
	var buf [MaxWordLen]byte
	p := int(l.offset(i / BlockSize))
	n, p := readSuffix(buf[:0], l.data, p)
	for range i % BlockSize {
		n, p = readSuffix(n[:l.data[p]], l.data, p+1)
	}
	return string(n)
}

// readSuffix appends the bytes from p up to the next NUL and returns the position after it.
func readSuffix(dst, data []byte, p int) ([]byte, int) {
	end := p + bytes.IndexByte(data[p:], 0)
	return append(dst, data[p:end]...), end + 1
}

// WriteTo writes all words, one per line, decoding the blocks sequentially.
func (l *List) WriteTo(w io.Writer) (int64, error) {
	var buf [MaxWordLen + 1]byte
	var total int64
	p := 0
	cur := buf[:0]
	for i := range l.count {
		if i%BlockSize == 0 {
			cur, p = readSuffix(buf[:0], l.data, p)
		} else {
			cur, p = readSuffix(cur[:l.data[p]], l.data, p+1)
		}
		n, err := w.Write(append(cur, '\n'))
		total += int64(n)
		if err != nil {
			return total, err
		}
	}
	return total, nil
}
