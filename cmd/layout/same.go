package main

import (
	"go/scanner"
	"go/token"
	"slices"
)

// same says whether two files hold the same code and comments, whatever their
// line breaks, and the commas before their closing brackets.
func same(a, b []byte) bool { return slices.Equal(words(a), words(b)) }

// words are a file's names, signs, texts and comments. The comments come last,
// as one may move past a comma.
func words(src []byte) []string {
	var s scanner.Scanner
	s.Init(token.NewFileSet().AddFile("", -1, len(src)), src, nil, scanner.ScanComments)
	var code, comments []string
	for {
		switch _, t, text := s.Scan(); t {
		case token.EOF:
			return append(code, comments...)
		case token.COMMENT:
			comments = append(comments, text)
		case token.SEMICOLON: // most are a line's end
		case token.RPAREN, token.RBRACE:
			if last := len(code) - 1; last >= 0 && code[last] == "," {
				code = code[:last]
			}
			code = append(code, t.String())
		default:
			if text == "" || t.IsOperator() {
				text = t.String()
			}
			code = append(code, text)
		}
	}
}
