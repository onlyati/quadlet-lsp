package systemd

import (
	"os"
	"strings"
)

type ParserError struct {
	Text  string
	Token *Token
}

type Parser struct {
	File          *FileNode      // The parsed output
	Errors        []ParserError  // If there is any error during reading record it
	Path          string         // Location of the file
	LexerTokens   []Token        // Result of the lexer
	tokenIndex    int            // Which token we are in iteration
	commentBuffer []*CommentNode // Comments before statements are belongs to statement
}

func NewParser(path string) Parser {
	content, err := os.ReadFile(path)
	if err != nil {
		content = []byte{}
	}
	l := NewLexer(string(content))
	l.Run()
	parser := Parser{
		Path: path,
		File: &FileNode{
			Documents: []*CommentNode{},
			Sections:  []*SectionNode{},
		},
		tokenIndex:    -1,
		LexerTokens:   l.Tokens,
		commentBuffer: []*CommentNode{},
		Errors:        []ParserError{},
	}
	parser.Run()

	return parser
}

func NewParserFromMemory(path, content string) Parser {
	l := NewLexer(content)
	l.Run()
	parser := Parser{
		Path: path,
		File: &FileNode{
			Documents: []*CommentNode{},
			Sections:  []*SectionNode{},
		},
		tokenIndex:    -1,
		LexerTokens:   l.Tokens,
		commentBuffer: []*CommentNode{},
		Errors:        []ParserError{},
	}
	parser.Run()

	return parser
}

// Run method iterate over the tokens and create an AST.
func (p *Parser) Run() {
	token := p.consumeToken()
	for token != nil {
		if token.Type != TokenTypeComment && len(p.File.Documents) == 0 && len(p.File.Sections) == 0 {
			prevToken := p.prevToken()
			if prevToken != nil {
				if prevToken.Type == TokenTypeComment {
					p.File.Documents = p.commentBuffer
					p.commentBuffer = []*CommentNode{}
				}
			}
		}

		switch token.Type {
		case TokenTypeComment:
			p.parseComment(token)
		case TokenTypeSection:
			p.parseSection(token)
		case TokenTypeKeyword:
			p.parseAssignment(token)
		case TokenTypeValue, TokenTypeAssign, TokenTypeContSign:
			// The values are processed after Keyword so this should never hit
			// If this is hit, it is an unexpected token
			syntaxError := ParserError{
				Token: token,
				Text:  "unexpected token",
			}
			p.Errors = append(p.Errors, syntaxError)
		}

		token = p.consumeToken()
	}

	// Comments after the last statement are not belong to anything, keep
	// them to not lose them when the file is written back.
	if len(p.commentBuffer) > 0 {
		if len(p.File.Sections) == 0 {
			p.File.Documents = append(p.File.Documents, p.commentBuffer...)
		} else {
			p.File.Trailing = p.commentBuffer
		}
		p.commentBuffer = []*CommentNode{}
	}
}

func (p *Parser) parseComment(token *Token) {
	if len(p.commentBuffer) > 0 && len(p.File.Documents) == 0 && len(p.File.Sections) == 0 {
		// If there was an empty line, then it is a Quadlet document
		// and not belongs to section
		if token.StartPos.LineNumber-p.commentBuffer[len(p.commentBuffer)-1].EndPos.LineNumber > 1 {
			p.File.Documents = p.commentBuffer
			p.commentBuffer = []*CommentNode{}
		}
	}

	// Just buffer the comment and as soon we hit a different token
	// we will assign it there as document.
	comment := CommentNode{
		StartPos: NodePosition(token.StartPos),
		EndPos:   NodePosition(token.EndPos),
		Text:     &token.Text,
	}
	p.commentBuffer = append(p.commentBuffer, &comment)
}

func (p *Parser) parseSection(token *Token) {
	section := SectionNode{
		StartPos:    NodePosition(token.StartPos),
		EndPos:      NodePosition(token.EndPos),
		Text:        &token.Text,
		Documents:   p.commentBuffer,
		Assignments: []*AssignNode{},
	}
	p.File.Sections = append(p.File.Sections, &section)
	p.commentBuffer = []*CommentNode{}
}

func (p *Parser) parseAssignment(token *Token) {
	assignment := AssignNode{
		StartPos:  token.StartPos,
		EndPos:    token.EndPos,
		Documents: p.commentBuffer,
		Name:      &token.Text,
	}
	p.commentBuffer = []*CommentNode{}

	// If not in section it is an error
	if p.lastSection() == nil {
		p.Errors = append(p.Errors, ParserError{
			Text:  "keyword without section is invalid",
			Token: token,
		})
		return
	}

	// Next token should be an assign
	if p.peekToken() == nil {
		p.Errors = append(p.Errors, ParserError{
			Text:  "expects an '=' sign after keyword, it got end of file",
			Token: token,
		})
		return
	}
	if p.peekToken().StartPos.LineNumber != token.EndPos.LineNumber {
		p.Errors = append(p.Errors, ParserError{
			Text:  "expects an '=' sign after keyword, it got end of line",
			Token: token,
		})
		return
	}
	if p.peekToken().Type != TokenTypeAssign {
		p.Errors = append(p.Errors, ParserError{
			Text:  "expects an '=' sign after keyword, it got " + p.peekToken().Text,
			Token: token,
		})
		return
	}
	token = p.consumeToken()

	// Read until we read value and continue sign
	value := ValueNode{
		StartPos: token.EndPos,
	}
	valueString := strings.Builder{}
	startNotSet := true
	// An empty value, like 'Key=', is valid: it results an empty string value
	for p.peekToken() != nil && (p.peekToken().Type == TokenTypeValue || p.peekToken().Type == TokenTypeContSign) {
		token = p.consumeToken()

		if token.Type == TokenTypeContSign {
			if startNotSet {
				value.StartPos = NodePosition(token.StartPos)
				startNotSet = false
			}
		}

		if token.Type == TokenTypeValue {
			if startNotSet {
				value.StartPos = NodePosition(token.StartPos)
				startNotSet = false
			}
			valueString.WriteString(strings.TrimSpace(token.Text))
			valueString.WriteString(" ")
		}
	}

	value.EndPos = NodePosition(token.EndPos)
	value.continued = token.Type == TokenTypeContSign
	value.Value = new(strings.TrimSpace(valueString.String()))

	assignment.Value = &value
	p.lastSection().Assignments = append(p.lastSection().Assignments, &assignment)
}

func (p *Parser) consumeToken() *Token {
	p.tokenIndex++
	if p.tokenIndex == len(p.LexerTokens)-1 {
		return nil
	}
	return &p.LexerTokens[p.tokenIndex]
}

func (p *Parser) prevToken() *Token {
	if p.tokenIndex == 0 {
		return nil
	}
	return &p.LexerTokens[p.tokenIndex-1]
}

func (p *Parser) peekToken() *Token {
	if p.tokenIndex+1 < len(p.LexerTokens)-1 {
		return &p.LexerTokens[p.tokenIndex+1]
	}
	return nil
}

func (p *Parser) lastSection() *SectionNode {
	if len(p.File.Sections) == 0 {
		return nil
	}
	return p.File.Sections[len(p.File.Sections)-1]
}
