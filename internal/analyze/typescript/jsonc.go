package typescript

import "regexp"

// trailingComma matches a comma that directly precedes a closing brace or
// bracket, which strict JSON forbids.
var trailingComma = regexp.MustCompile(`,(\s*[}\]])`)

// stripJSONC removes // and /* */ comments outside strings, then trailing
// commas, so a JSONC document such as tsconfig.json passes encoding/json.
func stripJSONC(src []byte) []byte {
	s := jsoncScanner{src: src, out: make([]byte, 0, len(src))}
	for s.i < len(src) {
		s.step()
	}
	return trailingComma.ReplaceAll(s.out, []byte("$1"))
}

// jsoncScanner copies a JSONC document byte by byte, dropping comments.
type jsoncScanner struct {
	src                    []byte
	out                    []byte
	i                      int
	inStr, inLine, inBlock bool
}

// step consumes the byte at i, and the one after it when they form a
// comment marker or an escape.
func (s *jsoncScanner) step() {
	switch {
	case s.inLine:
		s.lineComment()
	case s.inBlock:
		s.blockComment()
	case s.inStr:
		s.stringByte()
	default:
		s.code()
	}
}

func (s *jsoncScanner) lineComment() {
	if s.src[s.i] == '\n' {
		s.inLine = false
		s.out = append(s.out, '\n')
	}
	s.i++
}

func (s *jsoncScanner) blockComment() {
	if s.at("*/") {
		s.inBlock = false
		s.i++
	}
	s.i++
}

func (s *jsoncScanner) stringByte() {
	c := s.src[s.i]
	s.out = append(s.out, c)
	s.i++
	if c == '\\' && s.i < len(s.src) {
		s.out = append(s.out, s.src[s.i])
		s.i++
		return
	}
	s.inStr = c != '"'
}

func (s *jsoncScanner) code() {
	switch {
	case s.at("//"):
		s.inLine = true
		s.i += 2
	case s.at("/*"):
		s.inBlock = true
		s.i += 2
	default:
		s.inStr = s.src[s.i] == '"'
		s.out = append(s.out, s.src[s.i])
		s.i++
	}
}

// at reports whether the two bytes at i are marker.
func (s *jsoncScanner) at(marker string) bool {
	return s.i+1 < len(s.src) && s.src[s.i] == marker[0] && s.src[s.i+1] == marker[1]
}
