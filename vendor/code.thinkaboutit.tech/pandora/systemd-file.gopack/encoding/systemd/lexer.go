// Package systemd is a systemd unit file parser.
package systemd

import (
	"strings"
	"unicode/utf8"
)

type TokenType string

const (
	TokenTypeComment  = "comment"   // For example: '# This is a comment' or '; This is a comment'
	TokenTypeSection  = "section"   // For example: '[Unit]'
	TokenTypeKeyword  = "keyword"   // Text before '='
	TokenTypeValue    = "value"     // Text after '='
	TokenTypeAssign   = "assign"    // The '=' character
	TokenTypeContSign = "cont_sign" // The '\' at the end of the line
	TokenTypeEOF      = "eof"       // End of file
)

type TokenPosition struct {
	LineNumber uint32
	Position   uint32
}

// inRange reports whether the position is between start and end, both
// inclusive.
func (p TokenPosition) inRange(start, end TokenPosition) bool {
	if p.LineNumber < start.LineNumber || p.LineNumber > end.LineNumber {
		return false
	}
	if p.LineNumber == start.LineNumber && p.Position < start.Position {
		return false
	}
	if p.LineNumber == end.LineNumber && p.Position > end.Position {
		return false
	}
	return true
}

type Token struct {
	StartPos TokenPosition // Where the token start
	EndPos   TokenPosition // Where the token ends
	Position uint32        // Start index of token in the input
	Length   uint32        // Length of the token
	Type     TokenType     // What kind of token it is
	Text     string        // Content of the token
}

func NewToken(
	startLineNumber, startInlinePosition uint32,
	endLineNumber, endInlinePosition uint32,
	position uint32,
	length uint32,
	tokenType TokenType,
	text string,
) Token {
	return Token{
		StartPos: TokenPosition{startLineNumber, startInlinePosition},
		EndPos:   TokenPosition{endLineNumber, endInlinePosition},
		Position: position,
		Length:   length,
		Type:     tokenType,
		Text:     text,
	}
}

type Lexer struct {
	Input             string  // Text that lexer process
	position          uint32  // Current position of the lexer
	readPosition      uint32  // Next reading position
	lineNumber        uint32  // Number of line is read in 'Position'
	lineStartPosition uint32  // Which 'Position' this line started
	character         rune    // Actual character
	Tokens            []Token // The processed tokens from the 'Input', this is the result

	// folding is true while the line right after a cont_sign ('\') is still
	// expected to be read as continued value content. It lives on the lexer
	// (not as a local in readKeyValuePair) because readKeyValuePair is
	// re-entered once per keyword: without this, a cont_sign left as the
	// last emitted token by a blank folded line would still look like an
	// active continuation to the *next*, unrelated keyword and swallow it.
	folding bool
}

func NewLexer(input string) *Lexer {
	l := &Lexer{
		Input:             input,
		position:          0,
		readPosition:      0,
		lineNumber:        0,
		lineStartPosition: 0,
		character:         0,
		Tokens:            []Token{},
	}
	l.readRune() // Set the first character

	return l
}

// Run method run through the read file and get the tokens. Function ends when
// reach the end of the file.
func (l *Lexer) Run() {
	l.nextToken()

	for l.LastToken().Type != TokenTypeEOF {
		l.nextToken()
	}
}

func (l *Lexer) LastToken() *Token {
	if len(l.Tokens) > 0 {
		return &l.Tokens[len(l.Tokens)-1]
	}
	return nil
}

// readRune method reads the next character. UTF16 compatible.
func (l *Lexer) readRune() {
	if l.readPosition >= uint32(len(l.Input)) {
		l.character = 0 // EOF
		l.position = l.readPosition
		return
	}

	r, width := utf8.DecodeRuneInString(l.Input[l.readPosition:])

	l.character = r
	l.position = l.readPosition
	l.readPosition += uint32(width)
}

func (l *Lexer) handleNewLine() {
	l.lineNumber++
	l.readRune() // Consume '\n'
	l.lineStartPosition = l.position
}

func (l *Lexer) skipInlineWhitespace() {
	for l.character == ' ' || l.character == '\t' || l.character == '\r' {
		l.readRune()
	}
}

func (l *Lexer) skipWhitespace() {
	for l.character == ' ' || l.character == '\t' || l.character == '\n' || l.character == '\r' {
		if l.character == '\n' {
			l.handleNewLine()
			continue
		}
		l.readRune()
	}
}

// isContSign reports whether the current character is a continuation sign,
// i.e. a '\\' followed only by inline whitespace until the end of the line.
// A '\\' anywhere else is part of the text.
func (l *Lexer) isContSign() bool {
	if l.character != '\\' {
		return false
	}
	for _, r := range l.Input[l.readPosition:] {
		switch r {
		case ' ', '\t', '\r':
			continue
		case '\n':
			return true
		default:
			return false
		}
	}
	return true // EOF
}

type readUntilParm struct {
	delimiters map[rune]any // What character until we want to read. Default is EOF
	tokenType  TokenType    // The result token's type
	readLast   bool         // Read the character after delimiter is found
	contSign   bool         // Stop also at a continuation sign
}

// readUntil is a regular reader to read until specified delimiters. This is
// used to fetch tokens like comment or section.
func (l *Lexer) readUntil(parms readUntilParm) Token {
	startByte := l.position
	startLine := l.lineNumber
	startInlinePos := Utf16Len(l.Input[l.lineStartPosition:l.position])

	parms.delimiters[0] = nil // Add end of line by default for safety reasons
	for {
		_, found := parms.delimiters[l.character]
		if found || (parms.contSign && l.isContSign()) {
			break
		}
		if l.character == '\n' {
			l.handleNewLine()
		} else {
			l.readRune()
		}
	}

	if parms.readLast || l.character == ']' {
		l.readRune()
	}

	// Trailing whitespace (including the '\r' of CRLF line endings) is not
	// part of the token, so its range covers only the meaningful text.
	endByte := startByte + uint32(len(strings.TrimRight(l.Input[startByte:l.position], " \t\r")))

	endLine := l.lineNumber
	endInlinePos := Utf16Len(l.Input[l.lineStartPosition:endByte])

	text := l.Input[startByte:endByte]

	return NewToken(
		startLine, startInlinePos,
		endLine, endInlinePos,
		startByte,
		Utf16Len(text),
		parms.tokenType,
		text,
	)
}

func (l *Lexer) readOneRune(tokenType TokenType) Token {
	startByte := l.position
	startLine := l.lineNumber
	startInlinePos := Utf16Len(l.Input[l.lineStartPosition:l.position])

	l.readRune()

	endLine := l.lineNumber
	endInlinePos := Utf16Len(l.Input[l.lineStartPosition:l.position])

	text := l.Input[startByte:l.position]

	return NewToken(
		startLine, startInlinePos,
		endLine, endInlinePos,
		startByte,
		Utf16Len(text),
		tokenType,
		text,
	)
}

func (l *Lexer) readKeyValuePair() {
	// enteredFoldLine tracks, within a single cont_sign's fold window,
	// whether we've already crossed the newline that moves from the
	// cont_sign's own line onto the line it folds in. A second newline
	// after that (i.e. the folded line was blank) means the continuation
	// contributed nothing and must end here.
	enteredFoldLine := false
	for {
		lastToken := l.LastToken()
		l.skipInlineWhitespace()

		switch l.character {
		case '\n':
			l.handleNewLine()
			if lastToken != nil && lastToken.Type == TokenTypeEOF {
				return
			}
			if !l.folding {
				return
			}
			if enteredFoldLine {
				l.folding = false
				return
			}
			enteredFoldLine = true
		case 0, '#', ';':
			return
		case '\\':
			if !l.isContSign() {
				l.readValueOrKeyword()
				continue
			}
			l.Tokens = append(l.Tokens, l.readOneRune(TokenTypeContSign))
			l.folding = true
			enteredFoldLine = false
		case '=':
			l.Tokens = append(l.Tokens, l.readOneRune(TokenTypeAssign))
			valueToken := l.readUntil(readUntilParm{
				delimiters: map[rune]any{'\n': nil},
				tokenType:  TokenTypeValue,
				readLast:   false,
				contSign:   true,
			})
			if strings.TrimSpace(valueToken.Text) != "" {
				l.Tokens = append(l.Tokens, valueToken)
			}
		default:
			l.readValueOrKeyword()
		}
	}
}

// readValueOrKeyword reads a value if we are inside a continuation fold,
// else a keyword.
func (l *Lexer) readValueOrKeyword() {
	if l.folding {
		l.Tokens = append(l.Tokens, l.readUntil(readUntilParm{
			delimiters: map[rune]any{'\n': nil},
			tokenType:  TokenTypeValue,
			readLast:   false,
			contSign:   true,
		}))
		l.folding = false
		return
	}
	l.Tokens = append(l.Tokens, l.readUntil(readUntilParm{
		delimiters: map[rune]any{'=': nil, '\n': nil},
		tokenType:  TokenTypeKeyword,
		readLast:   false,
		contSign:   true,
	}))
}

func (l *Lexer) nextToken() {
	for {
		l.skipWhitespace()

		switch l.character {
		case '#', ';':
			l.Tokens = append(l.Tokens, l.readUntil(readUntilParm{
				delimiters: map[rune]any{'\n': nil},
				tokenType:  TokenTypeComment,
				readLast:   false,
			}))
		case '[', ']':
			l.Tokens = append(l.Tokens, l.readUntil(readUntilParm{
				delimiters: map[rune]any{']': nil, '\n': nil},
				tokenType:  TokenTypeSection,
				readLast:   false,
			}))
		case 0:
			l.Tokens = append(l.Tokens, NewToken(
				l.lineNumber,
				l.position-l.lineStartPosition,
				l.lineNumber,
				l.position-l.lineStartPosition,
				l.position,
				0,
				TokenTypeEOF,
				"",
			))
			return
		default:
			// Here we looking for key-value pairs like 'Pod=foo.pod'. Anything
			// else on the line is read as keyword too, so the parser can
			// report it instead of silently dropping the line.
			l.readKeyValuePair()
		}
	}
}
