package util

import (
	"bytes"
)

type Error struct {
	Pos int
	Msg string
}

func Format(file string, src []byte, e Error) string {
	p := e.Pos
	if p > len(src) {
		p = len(src)
	}
	bytes.
}
