package http01

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// parseForwardedHeader parses the value of a `Forwarded` header.
//
// https://www.rfc-editor.org/rfc/rfc7239.html#section-4
func parseForwardedHeader(value string) ([]map[string]string, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	p := forwardedParser{s: value}

	var elements []map[string]string

	for !p.eof() {
		element, err := p.parseElement()
		if err != nil {
			return nil, err
		}

		if element != nil {
			elements = append(elements, element)
		}
	}

	if len(elements) == 0 {
		return nil, errors.New("no Forwarded element found")
	}

	return elements, nil
}

type forwardedParser struct {
	s   string
	pos int
}

func (p *forwardedParser) eof() bool {
	return p.pos >= len(p.s)
}

func (p *forwardedParser) skipOWS() {
	for !p.eof() && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t') {
		p.pos++
	}
}

// parseElement parses `forwarded-element` and consumes the trailing ','.
// It returns nil for an empty element.
func (p *forwardedParser) parseElement() (map[string]string, error) {
	var element map[string]string

	for {
		p.skipOWS()

		if p.eof() {
			return element, nil
		}

		switch p.s[p.pos] {
		case ',':
			p.pos++

			return element, nil
		case ';':
			p.pos++

			continue
		}

		name, value, err := p.parsePair()
		if err != nil {
			return nil, err
		}

		if element == nil {
			element = make(map[string]string, 4)
		}

		if _, ok := element[name]; ok {
			return nil, fmt.Errorf("duplicate parameter %q", name)
		}

		element[name] = value
	}
}

// parsePair parses `token "=" value` and stops on the following ';', ',' or the end of the input.
func (p *forwardedParser) parsePair() (name, value string, err error) {
	start := p.pos

	for !p.eof() && p.s[p.pos] != '=' && p.s[p.pos] != ';' && p.s[p.pos] != ',' {
		p.pos++
	}

	name = strings.Trim(p.s[start:p.pos], " \t")

	if p.eof() || p.s[p.pos] != '=' {
		return "", "", fmt.Errorf("invalid pair %q: missing '='", name)
	}

	if !isToken(name) {
		return "", "", fmt.Errorf("invalid parameter name %q", name)
	}

	p.pos++
	p.skipOWS()

	value, err = p.parseValue()
	if err != nil {
		return "", "", fmt.Errorf("parameter %q: %w", name, err)
	}

	return strings.ToLower(name), value, nil
}

// parseValue parses `token / quoted-string`.
func (p *forwardedParser) parseValue() (string, error) {
	if p.eof() || p.s[p.pos] != '"' {
		return p.parseToken()
	}

	p.pos++

	start := p.pos
	hasEscape := false

	for p.pos < len(p.s) && p.s[p.pos] != '"' {
		if p.s[p.pos] == '\\' {
			hasEscape = true
			p.pos++
		}

		p.pos++
	}

	if p.pos >= len(p.s) {
		return "", fmt.Errorf("unterminated quoted-string %q", p.s[start-1:])
	}

	inner := p.s[start:p.pos]
	p.pos++

	p.skipOWS()

	if !p.eof() && p.s[p.pos] != ';' && p.s[p.pos] != ',' {
		return "", fmt.Errorf("unterminated quoted-string %q", p.s[start-1:p.pos+1])
	}

	// Fast path: nothing to unescape, so no allocation is needed.
	if !hasEscape && utf8.ValidString(inner) {
		return inner, nil
	}

	return unquote(inner), nil
}

func (p *forwardedParser) parseToken() (string, error) {
	start := p.pos

	for !p.eof() && p.s[p.pos] != ';' && p.s[p.pos] != ',' {
		p.pos++
	}

	raw := strings.TrimRight(p.s[start:p.pos], " \t")
	if !isToken(raw) {
		return "", fmt.Errorf("invalid token %q", raw)
	}

	return raw, nil
}

// unquote removes the quoted-pair escapes of the content of a quoted-string.
func unquote(inner string) string {
	var sb strings.Builder

	sb.Grow(len(inner))

	escaped := false

	for _, r := range inner {
		if !escaped && r == '\\' {
			escaped = true

			continue
		}

		sb.WriteRune(r)

		escaped = false
	}

	return sb.String()
}

// isToken checks RFC 7230 `token` (1*tchar).
func isToken(s string) bool {
	if s == "" {
		return false
	}

	for i := range len(s) {
		if !isTChar(s[i]) {
			return false
		}
	}

	return true
}

// tcharLow and tcharHigh are bitmaps of the RFC 7230 `tchar` ASCII characters:
// bit n of tcharLow is the character n, and bit n of tcharHigh is the character n+64.
//
//	!#$%&'*+-.0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ^_`abcdefghijklmnopqrstuvwxyz|~
const (
	tcharLow  uint64 = 0x03ff6cfa00000000
	tcharHigh uint64 = 0x57ffffffc7fffffe
)

// isTChar checks RFC 7230 `tchar`.
func isTChar(c byte) bool {
	switch {
	case c < 64:
		return tcharLow>>c&1 == 1
	case c < utf8.RuneSelf:
		return tcharHigh>>(c-64)&1 == 1
	default:
		return false
	}
}
