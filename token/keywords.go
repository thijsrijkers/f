package token

var keywords = func() map[string]Kind {
	m := make(map[string]Kind, keywordEnd-keywordBeg)
	for k := keywordBeg + 1; k < keywordEnd; k++ {
		m[k.String()] = k
	}

	return m
}()

func Lookup(word string) Kind {
	if k, ok := keywords[word]; ok {
		return k
	}

	return Ident
}

var operators = func() map[string]Kind {
	m := make(map[string]Kind, operatorEnd-operatorBeg)
	for k := operatorBeg + 1; k < operatorEnd; k++ {
		m[k.String()] = k
	}

	return m
}()

func LookupOperator(s string) (Kind, bool) {
	k, ok := operators[s]
	return k, ok
}
