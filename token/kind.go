package token

type Kind int

const (
	Illegal Kind = iota
	EOF

	literalBeg
	Ident
	Int
	String
	literalEnd

	operatorBeg
	Plus    // +
	Minus   // -
	Star    // *
	Slash   // /
	Percent // %

	Eq        // ==
	NotEq     // !=
	Less      // <
	LessEq    // <=
	Greater   // >
	GreaterEq // >=

	AndAnd // &&
	OrOr   // ||
	Not    // !

	Assign // =
	Define // :=
	Inc    // ++
	Dec    // --

	LParen    // (
	RParen    // )
	LBrace    // {
	RBrace    // }
	LBracket  // [
	RBracket  // ]
	Comma     // ,
	Dot       // .
	Semicolon // ; or an inserted newline
	operatorEnd

	keywordBeg
	Func
	Return
	If
	Else
	For
	Break
	Continue
	True
	False
	keywordEnd
)

var names = [...]string{
	Illegal: "Illegal",
	EOF:     "EOF",

	Ident:  "Ident",
	Int:    "Int",
	String: "String",

	Plus:    "+",
	Minus:   "-",
	Star:    "*",
	Slash:   "/",
	Percent: "%",

	Eq:        "==",
	NotEq:     "!=",
	Less:      "<",
	LessEq:    "<=",
	Greater:   ">",
	GreaterEq: ">=",

	AndAnd: "&&",
	OrOr:   "||",
	Not:    "!",

	Assign: "=",
	Define: ":=",
	Inc:    "++",
	Dec:    "--",

	LParen:    "(",
	RParen:    ")",
	LBrace:    "{",
	RBrace:    "}",
	LBracket:  "[",
	RBracket:  "]",
	Comma:     ",",
	Dot:       ".",
	Semicolon: ";",

	Func:     "func",
	Return:   "return",
	If:       "if",
	Else:     "else",
	For:      "for",
	Break:    "break",
	Continue: "continue",
	True:     "true",
	False:    "false",
}

func (k Kind) String() string {
	if k >= 0 && int(k) < len(names) && names[k] != "" {
		return names[k]
	}
	return "Kind(?)"
}

func (k Kind) IsLiteral() bool  { return literalBeg < k && k < literalEnd }
func (k Kind) IsOperator() bool { return operatorBeg < k && k < operatorEnd }
func (k Kind) IsKeyword() bool  { return keywordBeg < k && k < keywordEnd }

const LowestPrec = 0

func (k Kind) Precedence() int {
	switch k {
	case OrOr:
		return 1
	case AndAnd:
		return 2
	case Eq, NotEq, Less, LessEq, Greater, GreaterEq:
		return 3
	case Plus, Minus:
		return 4
	case Star, Slash, Percent:
		return 5
	}
	return LowestPrec
}

type Token struct {
	Kind Kind
	Text string
	Pos  Pos
}
