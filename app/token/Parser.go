package token

import "unicode"

type Token = string

type ParseState int

const (
	NORMAL ParseState = iota
	QUOTED
	DOUBLE_QUOTED
)

type TokenParser struct {
	tokens       []Token
	currentToken string
	currentState ParseState
}

func (p *TokenParser) GetTokens() []Token {
	return p.tokens
}

func NewTokenParser(input string) *TokenParser {
	tokenParser := &TokenParser{tokens: []Token{}}
	tokenParser.parse(input)
	return tokenParser
}

func (p *TokenParser) parse(input string) {
	for _, char := range input {
		switch p.currentState {
		case NORMAL:
			p.handleNormalState(char)
		case QUOTED:
			p.handleQuotedState(char)
		case DOUBLE_QUOTED:
			p.handleDoubleQuotedState(char)
		}
	}

	if len(p.currentToken) > 0 {
		p.tokens = append(p.tokens, Token(p.currentToken))
		p.currentToken = ""
	}
}

func (p *TokenParser) handleNormalState(char rune) {
	if char == '\'' {
		p.currentState = QUOTED
	} else if char == '"' {
		p.currentState = DOUBLE_QUOTED
	} else if !unicode.IsSpace(char) {
		p.currentToken += string(char)
	} else if unicode.IsSpace(char) && len(p.currentToken) > 0 {
		p.tokens = append(p.tokens, Token(p.currentToken))
		p.currentToken = ""
	}
}

func (p *TokenParser) handleQuotedState(char rune) {
	if char == '\'' {
		p.currentState = NORMAL
	} else if char == '"' {
		panic("double quote in quoted state")
	} else {
		p.currentToken += string(char)
	}
}

func (p *TokenParser) handleDoubleQuotedState(char rune) {
	if char == '"' {
		p.currentState = NORMAL
	} else {
		p.currentToken += string(char)
	}
}
