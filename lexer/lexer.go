package lexer

import (
	"fmt"
	"unicode"
	"unicode/utf8"

	"f/token"
)

type ErrorHandler func(pos token.Pos, msg string)

type Lexer struct {
	src  []byte
	file *token.File
	err  ErrorHandler

	ch         rune
	offset     int
	rdOffset   int
	insertSemi bool

	ErrorCount int
}

func New(file *token.File, src []byte, err ErrorHandler) *Lexer {
	l := &Lexer{src: src, file: file, err: err}
	l.advance()

	return l
}

func All(file *token.File, src []byte, report ErrorHandler) []token.Token {
	l := New(file, src, report)
	var tokens []token.Token

	for {
		tok := l.Next()
		tokens = append(tokens, tok)
		if tok.Kind == token.EOF {
			return tokens
		}
	}
}

func (l *Lexer) Next() token.Token {
	l.skipWhitespace()
	start := l.offset

	switch {
	case l.ch == -1 && l.insertSemi, l.ch == '\n':
		l.advance()
		return l.semicolon(start)
	case l.ch == '/' && l.peek() == '/':
		l.skipLineComment()
		return l.Next()
	case l.ch == '/' && l.peek() == '*':
		if l.skipBlockComment() && l.insertSemi {
			return l.semicolon(start)
		}
		return l.Next()
	}

	kind := l.scan()
	l.insertSemi = endsStatement[kind]

	return token.Token{Kind: kind, Text: string(l.src[start:l.offset]), Pos: token.Pos(start)}
}

func (l *Lexer) scan() token.Kind {
	start := l.offset

	switch {
	case l.ch == -1:
		return token.EOF
	case isLetter(l.ch):
		l.scanIdent()
		return token.Lookup(string(l.src[start:l.offset]))
	case isDigit(l.ch):
		l.scanNumber()
		return token.Int
	case l.ch == '"':
		l.scanString()
		return token.String
	}

	return l.scanOperator()
}

func (l *Lexer) semicolon(start int) token.Token {
	l.insertSemi = false
	return token.Token{Kind: token.Semicolon, Text: "\n", Pos: token.Pos(start)}
}

var endsStatement = map[token.Kind]bool{
	token.Ident: true, token.Int: true, token.String: true,
	token.Return: true, token.Break: true, token.Continue: true,
	token.True: true, token.False: true,
	token.RParen: true, token.RBracket: true, token.RBrace: true,
	token.Inc: true, token.Dec: true,
}

func (l *Lexer) advance() {
	if l.ch == '\n' {
		l.file.AddLine(l.rdOffset)
	}

	l.offset = l.rdOffset
	if l.rdOffset >= len(l.src) {
		l.ch = -1
		return
	}

	r, w := utf8.DecodeRune(l.src[l.rdOffset:])
	if r == utf8.RuneError && w == 1 {
		l.error(l.offset, "invalid UTF-8 encoding")
	}

	l.rdOffset += w
	l.ch = r
}

func (l *Lexer) peek() byte {
	if l.rdOffset < len(l.src) {
		return l.src[l.rdOffset]
	}
	return 0
}

func (l *Lexer) error(offset int, msg string) {
	l.ErrorCount++
	if l.err != nil {
		l.err(token.Pos(offset), msg)
	}
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\r' || l.ch == '\n' && !l.insertSemi {
		l.advance()
	}
}

func (l *Lexer) skipLineComment() {
	for l.ch != '\n' && l.ch != -1 {
		l.advance()
	}
}

func (l *Lexer) skipBlockComment() (hadNewline bool) {
	start := l.offset
	l.advance()
	l.advance()

	for !(l.ch == '*' && l.peek() == '/') {
		if l.ch == -1 {
			l.error(start, "comment not terminated")
			return hadNewline
		}
		hadNewline = hadNewline || l.ch == '\n'
		l.advance()
	}

	l.advance()
	l.advance()

	return hadNewline
}

func (l *Lexer) scanIdent() {
	for isLetter(l.ch) || isDigit(l.ch) {
		l.advance()
	}
}

func (l *Lexer) scanNumber() {
	for isDigit(l.ch) {
		l.advance()
	}
}

func (l *Lexer) scanString() {
	start := l.offset
	l.advance()

	for l.ch != '"' {
		if l.ch == '\n' || l.ch == -1 {
			l.error(start, "string not terminated")
			return
		}
		if l.ch == '\\' {
			l.advance()
		}
		l.advance()
	}

	l.advance()
}

const maxOperatorLen = 2

func (l *Lexer) scanOperator() token.Kind {
	for n := min(maxOperatorLen, len(l.src)-l.offset); n > 0; n-- {
		kind, ok := token.LookupOperator(string(l.src[l.offset : l.offset+n]))
		if !ok {
			continue
		}

		for range n {
			l.advance()
		}

		return kind
	}

	l.error(l.offset, fmt.Sprintf("unexpected character %q", l.ch))
	l.advance()

	return token.Illegal
}

func isLetter(ch rune) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_' ||
		ch >= utf8.RuneSelf && unicode.IsLetter(ch)
}

func isDigit(ch rune) bool { return '0' <= ch && ch <= '9' }
