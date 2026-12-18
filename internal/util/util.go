package util

import (
	"bytes"
	"fmt"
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
	before := src[:p]
	line := bytes.Count(before, []byte{'\n'}) + 1
	col := p - bytes.LastIndexByte(before, '\n')
	return fmt.Sprintf("%s:%d:%d: %s", file, line, col, e.Msg)
}
