package token

import (
	"fmt"
	"sort"
)

type Pos int

const NoPos Pos = -1

type File struct {
	Name  string
	lines []int
}

func NewFile(name string) *File {
	return &File{Name: name, lines: []int{0}}
}

func (f *File) AddLine(offset int) {
	if offset > f.lines[len(f.lines)-1] {
		f.lines = append(f.lines, offset)
	}
}

type Position struct {
	File   string
	Line   int
	Column int
}

func (p Position) String() string {
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column)
}

func (f *File) Position(p Pos) Position {
	if p == NoPos {
		return Position{File: f.Name}
	}

	i := sort.SearchInts(f.lines, int(p)+1) - 1
	return Position{File: f.Name, Line: i + 1, Column: int(p) - f.lines[i] + 1}
}
