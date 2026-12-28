/*
 * Copyright 2025 Pouya Vedadiyan
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package lang

import (
	"fmt"
	"strconv"
	"strings"
)

// tokenInvalid is a token that the grammar does not know.
const tokenInvalid = 2

// yyLex splits an expression into tokens and receives the result of the parser.
type yyLex struct {
	input  string
	pos    int
	result ExprNode
	error  error
}

// Lex returns the next token, or 0 at the end.
func (l *yyLex) Lex(lval *yySymType) int {
	// Skip whitespace
	for l.pos < len(l.input) && (isWhitespace(l.input[l.pos])) {
		l.pos++
	}

	if l.pos >= len(l.input) {
		return 0 // EOF
	}

	// Names and keywords
	if isLetter(l.input[l.pos]) {
		token, newPos := l.readIdentifier(lval)
		l.pos = newPos
		switch lval.str {
		case "and":
			return AND
		case "or":
			return OR
		case "not":
			return NOT
		case "in":
			return IN
		case "true":
			lval.boolean = true
			return BOOLEAN
		case "false":
			lval.boolean = false
			return BOOLEAN
		}
		return token
	}

	// Two-character operators
	if l.pos+1 < len(l.input) {
		twoChar := l.input[l.pos : l.pos+2]
		switch twoChar {
		case "==":
			l.pos += 2
			return EQ
		case "!=":
			l.pos += 2
			return NE
		case "<=":
			l.pos += 2
			return LE
		case ">=":
			l.pos += 2
			return GE
		}
	}

	ch := l.input[l.pos]

	switch ch {
	case '(':
		l.pos++
		return LPAREN
	case ')':
		l.pos++
		return RPAREN
	case '[':
		l.pos++
		return LBRACKET
	case ']':
		l.pos++
		return RBRACKET
	case '.':
		l.pos++
		return DOT
	case ',':
		l.pos++
		return COMMA
	case '+':
		l.pos++
		return int(ch)
	case '-':
		l.pos++
		return int(ch)
	case '*':
		l.pos++
		return int(ch)
	case '/':
		l.pos++
		return int(ch)
	case '=':
		l.pos++
		return EQ
	case '<':
		l.pos++
		return LT
	case '>':
		l.pos++
		return GT
	case '\'':
		if token, newPos := l.readSingleQuotedString(lval); token != 0 {
			l.pos = newPos
			return token
		}
		return l.invalid("text is not closed")
	case '"':
		if token, newPos := l.readDoubleQuotedString(lval); token != 0 {
			l.pos = newPos
			return token
		}
		return l.invalid("text is not closed")
	case '?':
		{
			l.pos++
			return QMARK
		}
	case ':':
		{
			l.pos++
			return COLON
		}
	default:
		if ch >= '0' && ch <= '9' {
			if token, newPos := l.readNumber(lval); token != 0 {
				l.pos = newPos
				return token
			}
			return l.invalid("number is invalid")
		}
	}
	return l.invalid("unknown character")
}

// invalid stores an error for the current position. It returns a token that no
// expression can contain. The end of the input would make the part before it valid.
func (l *yyLex) invalid(message string) int {
	if l.error == nil {
		l.Error("syntax error: " + message)
	}
	return tokenInvalid
}

// readSingleQuotedString reads a text in single quotes.
func (l *yyLex) readSingleQuotedString(lval *yySymType) (int, int) {
	return l.readQuoted(lval, '\'', STRING)
}

// readDoubleQuotedString reads a text in double quotes.
func (l *yyLex) readDoubleQuotedString(lval *yySymType) (int, int) {
	return l.readQuoted(lval, '"', DSTRING)
}

// readQuoted reads a text up to the closing quote.
func (l *yyLex) readQuoted(lval *yySymType, quote byte, token int) (int, int) {
	start := l.pos + 1 // Skip opening quote
	pos := start
	escaped := false
	for pos < len(l.input) && l.input[pos] != quote {
		if l.input[pos] == '\\' {
			escaped = true
			pos++
		}
		pos++
	}
	if pos >= len(l.input) {
		return 0, l.pos // Error - unclosed string
	}
	lval.str = l.input[start:pos]
	if escaped {
		lval.str = unescape(lval.str)
	}
	return token, pos + 1
}

// unescape replaces the escapes \', \", \\, \n, \r and \t. Others are kept, so that a
// regular expression such as '\d+' does not need two backslashes.
func unescape(text string) string {
	out := new(strings.Builder)
	out.Grow(len(text))
	for i := 0; i < len(text); i++ {
		if text[i] != '\\' || i+1 == len(text) {
			out.WriteByte(text[i])
			continue
		}
		i++
		switch text[i] {
		case '\'', '"', '\\':
			out.WriteByte(text[i])
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 't':
			out.WriteByte('\t')
		default:
			out.WriteByte('\\')
			out.WriteByte(text[i])
		}
	}
	return out.String()
}

// readNumber reads a number.
func (l *yyLex) readNumber(lval *yySymType) (int, int) {
	start := l.pos
	pos := l.pos
	for pos < len(l.input) && ((l.input[pos] >= '0' && l.input[pos] <= '9') || l.input[pos] == '.') {
		pos++
	}
	if pos > start {
		num, err := strconv.ParseFloat(l.input[start:pos], 64)
		if err != nil {
			return 0, l.pos
		}
		lval.num = num
		return NUMBER, pos
	}
	return 0, l.pos
}

// readIdentifier reads a name or a keyword.
func (l *yyLex) readIdentifier(lval *yySymType) (int, int) {
	start := l.pos
	pos := l.pos
	for pos < len(l.input) {
		ch := l.input[pos]
		if !isLetter(ch) && (ch < '0' || ch > '9') {
			break
		}
		pos++
	}
	if pos > start {
		lval.str = l.input[start:pos]
		return IDENTIFIER, pos
	}
	return 0, l.pos
}

// isLetter returns whether a name can start with ch.
func isLetter(ch byte) bool {
	return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch == '_'
}

// isWhitespace returns whether ch separates tokens.
func isWhitespace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}

// Error stores the first error with its position.
func (l *yyLex) Error(s string) {
	if l.error != nil {
		return
	}

	// Find the current token or problematic area
	start := l.pos
	end := l.pos

	// If we're at EOF, back up to show last token
	if l.pos >= len(l.input) {
		start = len(l.input) - 1
		if start < 0 {
			start = 0
		}
	}

	// Extend backwards to find token start
	for start > 0 && !isWhitespace(l.input[start-1]) {
		start--
	}

	// Extend forwards to find token end
	for end < len(l.input) && !isWhitespace(l.input[end]) {
		end++
	}

	// Extract the problematic token
	var token string
	if start < len(l.input) && end <= len(l.input) && start < end {
		token = l.input[start:end]
	} else {
		token = "<EOF>"
	}

	// Create context around the error
	contextStart := 0
	if l.pos > 20 {
		contextStart = l.pos - 20
	}
	contextEnd := len(l.input)
	if l.pos+20 < len(l.input) {
		contextEnd = l.pos + 20
	}

	context := l.input[contextStart:contextEnd]

	// Calculate relative position in context for pointer
	relativePos := l.pos - contextStart
	if relativePos < 0 {
		relativePos = 0
	}
	if relativePos > len(context) {
		relativePos = len(context)
	}

	// Create pointer string
	pointer := ""
	for i := 0; i < relativePos-len(token); i++ {
		if context[i] == '\t' {
			pointer += "\t"
		} else {
			pointer += " "
		}
	}
	pointer += "^"

	l.error = fmt.Errorf("%s near token '%s' at position %d\n%s\n%s",
		s, token, l.pos-len(token), context, pointer)
}
