package main

import (
	_ "embed"

	"github.com/mgit-at/ppgen/internal/frontcode"
)

// words.bin is generated, see README.md ("Word list").
//
//go:embed words.bin
var wordsBin []byte

var words = mustList(wordsBin)

func mustList(b []byte) *frontcode.List {
	l, err := frontcode.New(b)
	if err != nil {
		panic(err)
	}
	return l
}
