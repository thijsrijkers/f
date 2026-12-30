package tests

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"f/lexer"
	"f/token"
)

func lex(src string) (tokens string, errs []string) {
	file := token.NewFile("test.f")
	l := lexer.New(file, []byte(src), func(pos token.Pos, msg string) {
		p := file.Position(pos)
		errs = append(errs, fmt.Sprintf("%d:%d %s", p.Line, p.Column, msg))
	})
	var parts []string
	for tok := l.Next(); tok.Kind != token.EOF; tok = l.Next() {
		if tok.Kind.IsLiteral() {
			parts = append(parts, tok.Text)
		} else {
			parts = append(parts, tok.Kind.String())
		}
	}
	return strings.Join(parts, " "), errs
}

func TestTokens(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"empty", "", ""},
		{"define", "x := 1\n", "x := 1 ;"},
		{"semicolon at end of file", "x := 1", "x := 1 ;"},
		{"no semicolon after open brace", "if a {\n", "if a {"},
		{"semicolon after close brace", "func f() {\n}\n", "func f ( ) { } ;"},
		{"semicolon after return", "return\n", "return ;"},
		{"semicolon after increment", "i++\n", "i ++ ;"},
		{"explicit semicolons", "for i := 0; i < 3; i++ {", "for i := 0 ; i < 3 ; i ++ {"},
		{"comparison operators", "a <= b == c != d >= e", "a <= b == c != d >= e ;"},
		{"logic operators", "a && b || !c", "a && b || ! c ;"},
		{"keywords", "true false break continue else", "true false break continue else"},
		{"line comment ends statement", "x // note\ny", "x ; y ;"},
		{"block comment with newline ends statement", "x /* a\nb */ y", "x ; y ;"},
		{"block comment on one line", "x /* a */ y", "x y ;"},
		{"string with escaped quote", `s := "a\"b"`, `s := "a\"b" ;`},
		{"unicode identifier", "größe := 1", "größe := 1 ;"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, errs := lex(tt.src)
			if len(errs) > 0 {
				t.Fatalf("unexpected errors: %v", errs)
			}
			if got != tt.want {
				t.Errorf("lex(%q)\n got: %s\nwant: %s", tt.src, got, tt.want)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"unterminated string", `x := "abc`, "1:6 string not terminated"},
		{"string across lines", "\"abc\ndef\"", "1:1 string not terminated"},
		{"unexpected character", "x\n  @", "2:3 unexpected character '@'"},
		{"unterminated comment", "x /* y", "1:3 comment not terminated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := lex(tt.src)
			if len(errs) == 0 || errs[0] != tt.want {
				t.Errorf("lex(%q) errors = %v, want first %q", tt.src, errs, tt.want)
			}
		})
	}
}

func TestFibFixture(t *testing.T) {
	src, err := os.ReadFile("fixtures/fib.f")
	if err != nil {
		t.Fatal(err)
	}
	got, errs := lex(string(src))
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	want := "func fib ( n int ) int { " +
		"if n < 2 { return n ; } ; " +
		"return fib ( n - 1 ) + fib ( n - 2 ) ; } ; " +
		"func main ( ) { " +
		"for i := 0 ; i < 10 ; i ++ { print ( fib ( i ) ) ; } ; } ;"
	if got != want {
		t.Errorf("fib.f\n got: %s\nwant: %s", got, want)
	}
}

func TestBadFixture(t *testing.T) {
	src, err := os.ReadFile("fixtures/bad.f")
	if err != nil {
		t.Fatal(err)
	}
	_, errs := lex(string(src))
	want := []string{
		"2:11 string not terminated",
		"3:10 unexpected character '@'",
		"4:10 unexpected character '#'",
		"7:1 comment not terminated",
	}
	if strings.Join(errs, "\n") != strings.Join(want, "\n") {
		t.Errorf("bad.f errors\n got: %q\nwant: %q", errs, want)
	}
}
