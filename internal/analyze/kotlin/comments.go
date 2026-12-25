package kotlin

import (
	"bytes"
	"slices"
)

// templateFrame records one enclosing string literal paused at `${`.
type templateFrame struct {
	raw    bool
	braces int
}

// commentBlanker scans Kotlin source once in linear time and blanks every
// balanced `/* ... */` block comment (including KDoc and nested comments)
// with ASCII spaces, keeping `\n` and `\r` so every byte offset, line and
// column stays unchanged.
type commentBlanker struct {
	src     []byte
	out     []byte
	pos     int
	frames  []templateFrame
	strings stringScanner
}

// blankBlockComments returns a copy of src with every balanced block comment
// replaced by spaces (preserving line breaks), or (nil, false) when src has
// no balanced block comment.
func blankBlockComments(src []byte) ([]byte, bool) {
	b := commentBlanker{src: src, strings: stringScanner{src: src}}
	return b.blank()
}

func (b *commentBlanker) blank() ([]byte, bool) {
	for b.pos < len(b.src) {
		n := bytes.IndexAny(b.src[b.pos:], "/\"'`{}")
		if n < 0 {
			break
		}
		b.pos += n
		b.step(b.src[b.pos])
	}
	return b.out, b.out != nil
}

func (b *commentBlanker) step(ch byte) {
	switch ch {
	case '/':
		b.scanSlash()
	case '"':
		b.scanString()
	case '\'':
		b.pos = b.strings.skipChar(b.pos + 1)
	case '`':
		b.pos = skipUntil(b.src, b.pos+1, "`\r\n")
	case '{':
		b.openBrace()
	case '}':
		b.closeBrace()
	}
}

func (b *commentBlanker) scanSlash() {
	if hasByteAt(b.src, b.pos+1, '/') {
		b.pos = skipUntil(b.src, b.pos+2, "\r\n")
		return
	}
	if !hasByteAt(b.src, b.pos+1, '*') {
		b.pos++
		return
	}
	end, closed := scanBlockComment(b.src, b.pos)
	if closed {
		if b.out == nil {
			b.out = slices.Clone(b.src)
		}
		blankRange(b.out, b.pos, end)
	}
	b.pos = end
}

func (b *commentBlanker) scanString() {
	raw := hasTripleQuote(b.src, b.pos)
	b.pos++
	if raw {
		b.pos += 2
	}
	b.resumeString(raw)
}

func (b *commentBlanker) resumeString(raw bool) {
	var template bool
	if raw {
		b.pos, template = b.strings.scanRaw(b.pos)
	} else {
		b.pos, template = b.strings.scanQuoted(b.pos)
	}
	if template {
		b.frames = append(b.frames, templateFrame{raw: raw})
	}
}

func (b *commentBlanker) openBrace() {
	b.pos++
	if n := len(b.frames); n > 0 {
		b.frames[n-1].braces++
	}
}

func (b *commentBlanker) closeBrace() {
	b.pos++
	n := len(b.frames)
	if n == 0 {
		return
	}
	if b.frames[n-1].braces > 0 {
		b.frames[n-1].braces--
		return
	}
	raw := b.frames[n-1].raw
	b.frames = b.frames[:n-1]
	b.resumeString(raw)
}

// stringScanner skips Kotlin string and character literals so comment-like
// sequences inside them are never modified.
type stringScanner struct {
	src []byte
}

// scanQuoted advances past a `"..."` literal starting right after the opening
// quote. It stops at the closing quote, a line break, EOF, or an unescaped
// `${` (returning template=true with next right after `${`).
func (s stringScanner) scanQuoted(pos int) (next int, template bool) {
	for pos < len(s.src) {
		n := bytes.IndexAny(s.src[pos:], "\\\"$\r\n")
		if n < 0 {
			return len(s.src), false
		}
		pos += n
		switch s.src[pos] {
		case '\\':
			pos = min(pos+2, len(s.src))
		case '$':
			if hasByteAt(s.src, pos+1, '{') {
				return pos + 2, true
			}
			pos++
		default:
			return pos + 1, false
		}
	}
	return pos, false
}

// scanRaw advances past a `"""..."""` literal starting right after the
// opening quotes. It stops after a closing run of three or more quotes, EOF,
// or `${` (returning template=true with next right after `${`).
func (s stringScanner) scanRaw(pos int) (next int, template bool) {
	for pos < len(s.src) {
		n := bytes.IndexAny(s.src[pos:], "\"$")
		if n < 0 {
			return len(s.src), false
		}
		pos += n
		if s.src[pos] == '$' {
			if hasByteAt(s.src, pos+1, '{') {
				return pos + 2, true
			}
			pos++
			continue
		}
		end, quotes := s.consumeQuotes(pos)
		pos = end
		if quotes >= 3 {
			return pos, false
		}
	}
	return pos, false
}

// consumeQuotes skips a run of consecutive `"` bytes starting at pos and
// returns the next offset and the number of quotes skipped.
func (s stringScanner) consumeQuotes(pos int) (next, count int) {
	start := pos
	for pos < len(s.src) && s.src[pos] == '"' {
		pos++
	}
	return pos, pos - start
}

// skipChar advances past a `'...'` character literal starting right after
// the opening quote, stopping at the closing quote, a line break or EOF.
func (s stringScanner) skipChar(pos int) int {
	for pos < len(s.src) {
		n := bytes.IndexAny(s.src[pos:], "\\'\r\n")
		if n < 0 {
			return len(s.src)
		}
		pos += n
		if s.src[pos] == '\\' {
			pos = min(pos+2, len(s.src))
			continue
		}
		return pos + 1
	}
	return pos
}

// scanBlockComment finds the end of a Kotlin block comment starting at start
// (where src[start:start+2] is "/*"), tracking nested `/* ... */` depth.
// It returns closed=false if EOF is reached before the comment closes.
func scanBlockComment(src []byte, start int) (end int, closed bool) {
	depth := 1
	for i := start + 2; i < len(src); {
		n := bytes.IndexAny(src[i:], "/*")
		if n < 0 {
			return len(src), false
		}
		i += n
		switch {
		case src[i] == '/' && hasByteAt(src, i+1, '*'):
			depth++
			i += 2
		case src[i] == '*' && hasByteAt(src, i+1, '/'):
			depth--
			i += 2
			if depth == 0 {
				return i, true
			}
		default:
			i++
		}
	}
	return len(src), false
}

// blankRange replaces every byte in dst[start:end] except `\n` and `\r` with
// an ASCII space.
func blankRange(dst []byte, start, end int) {
	for i := start; i < end; i++ {
		if dst[i] != '\n' && dst[i] != '\r' {
			dst[i] = ' '
		}
	}
}

// skipUntil returns the byte offset right after the first occurrence of any
// byte in chars starting at pos, or len(src) when none is found.
func skipUntil(src []byte, pos int, chars string) int {
	if n := bytes.IndexAny(src[pos:], chars); n >= 0 {
		return pos + n + 1
	}
	return len(src)
}

// hasByteAt reports whether at is in bounds of src and src[at] == want.
func hasByteAt(src []byte, at int, want byte) bool {
	return at < len(src) && src[at] == want
}

// hasTripleQuote reports whether src starts with `"""` at at.
func hasTripleQuote(src []byte, at int) bool {
	return at+2 < len(src) && src[at] == '"' && src[at+1] == '"' && src[at+2] == '"'
}
