package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// RepairJSON extracts the first JSON value from a ChatGPT response and repairs
// the small syntax mistakes that are common in hand-generated JSON: Markdown
// fences, comments, smart quotes, single-quoted strings, unquoted keys,
// trailing commas, missing commas, and truncated closing brackets.
//
// It intentionally does not guess missing application data. Schema validation
// is still performed by ParseArticle/ParseEnrichment/ParseReview afterwards.
func RepairJSON(raw string) (string, error) {
	if !utf8.ValidString(raw) {
		return "", errors.New("input is not valid UTF-8")
	}
	source := normalizeJSONText(raw)
	if strings.TrimSpace(source) == "" {
		return "", errors.New("JSON input is empty")
	}

	starts := jsonCandidateStarts(source)
	if len(starts) == 0 {
		starts = []int{0}
	}
	var lastErr error
	for _, start := range starts {
		p := &jsonRepairParser{source: source[start:]}
		value, err := p.parseValue()
		if err != nil {
			lastErr = err
			continue
		}
		if !json.Valid([]byte(value)) {
			lastErr = errors.New("repair result is not valid JSON")
			continue
		}
		var formatted bytes.Buffer
		if err := json.Indent(&formatted, []byte(value), "", "  "); err != nil {
			lastErr = err
			continue
		}
		return formatted.String(), nil
	}
	if lastErr == nil {
		lastErr = errors.New("no JSON object or array found")
	}
	return "", fmt.Errorf("could not repair JSON: %w", lastErr)
}

func normalizeJSONText(raw string) string {
	return strings.NewReplacer(
		"\u201c", "\"", // left double quotation mark
		"\u201d", "\"", // right double quotation mark
		"\u2018", "'", // left single quotation mark
		"\u2019", "'", // right single quotation mark
		"\u00a0", " ", // non-breaking space
	).Replace(strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n")))
}

func jsonCandidateStarts(source string) []int {
	starts := make([]int, 0, 2)
	for i := 0; i < len(source); i++ {
		if source[i] == '{' || source[i] == '[' {
			starts = append(starts, i)
		}
	}
	return starts
}

type jsonRepairParser struct {
	source string
	pos    int
}

func (p *jsonRepairParser) eof() bool { return p.pos >= len(p.source) }

func (p *jsonRepairParser) skipSpace() {
	for !p.eof() {
		for !p.eof() {
			r, size := utf8.DecodeRuneInString(p.source[p.pos:])
			if !unicode.IsSpace(r) {
				break
			}
			p.pos += size
		}
		if strings.HasPrefix(p.source[p.pos:], "//") {
			p.pos += 2
			for !p.eof() && p.source[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		if strings.HasPrefix(p.source[p.pos:], "/*") {
			if end := strings.Index(p.source[p.pos+2:], "*/"); end >= 0 {
				p.pos += end + 4
			} else {
				p.pos = len(p.source)
			}
			continue
		}
		break
	}
}

func (p *jsonRepairParser) parseValue() (string, error) {
	p.skipSpace()
	if p.eof() {
		return "", errors.New("unexpected end of input")
	}
	switch p.source[p.pos] {
	case '{':
		return p.parseObject()
	case '[':
		return p.parseArray()
	case '"', '\'':
		return p.parseString(false)
	default:
		return p.parseBareValue()
	}
}

func (p *jsonRepairParser) parseObject() (string, error) {
	p.pos++ // {
	var out strings.Builder
	out.WriteByte('{')
	first := true
	for {
		p.skipSpace()
		if p.eof() {
			out.WriteByte('}')
			return out.String(), nil
		}
		if p.source[p.pos] == '}' {
			p.pos++
			out.WriteByte('}')
			return out.String(), nil
		}
		if p.source[p.pos] == ',' || p.source[p.pos] == ';' {
			p.pos++
			continue
		}

		key, err := p.parseKey()
		if err != nil {
			return "", err
		}
		p.skipSpace()
		if !first {
			out.WriteByte(',')
		}
		first = false
		if !p.eof() && (p.source[p.pos] == ':' || p.source[p.pos] == '=') {
			p.pos++
		}
		p.skipSpace()
		var value string
		if p.eof() || p.source[p.pos] == ',' || p.source[p.pos] == '}' {
			value = "null"
		} else {
			value, err = p.parseValue()
			if err != nil {
				return "", err
			}
		}
		out.WriteString(key)
		out.WriteByte(':')
		out.WriteString(value)

		p.skipSpace()
		if p.eof() {
			out.WriteByte('}')
			return out.String(), nil
		}
		switch p.source[p.pos] {
		case ',':
			p.pos++ // also permits a trailing comma
		case ';':
			p.pos++
		case '}':
			p.pos++
			out.WriteByte('}')
			return out.String(), nil
		default:
			// A missing comma between two members is easy to repair when the
			// next token looks like another key.
			if p.canStartKey() {
				continue
			}
			return "", fmt.Errorf("expected comma or closing brace at byte %d", p.pos)
		}
	}
}

func (p *jsonRepairParser) parseArray() (string, error) {
	p.pos++ // [
	var out strings.Builder
	out.WriteByte('[')
	first := true
	for {
		p.skipSpace()
		if p.eof() {
			out.WriteByte(']')
			return out.String(), nil
		}
		if p.source[p.pos] == ']' {
			p.pos++
			out.WriteByte(']')
			return out.String(), nil
		}
		if p.source[p.pos] == ',' || p.source[p.pos] == ';' {
			p.pos++
			continue
		}
		if !first {
			out.WriteByte(',')
		}
		first = false
		value, err := p.parseValue()
		if err != nil {
			return "", err
		}
		out.WriteString(value)
		p.skipSpace()
		if p.eof() {
			out.WriteByte(']')
			return out.String(), nil
		}
		switch p.source[p.pos] {
		case ',':
			p.pos++
		case ';':
			p.pos++
		case ']':
			p.pos++
			out.WriteByte(']')
			return out.String(), nil
		default:
			if p.canStartValue() {
				continue
			}
			return "", fmt.Errorf("expected comma or closing bracket at byte %d", p.pos)
		}
	}
}

func (p *jsonRepairParser) parseKey() (string, error) {
	p.skipSpace()
	if p.eof() {
		return "", errors.New("object key is missing")
	}
	if p.source[p.pos] == '"' || p.source[p.pos] == '\'' {
		return p.parseString(true)
	}
	start := p.pos
	for !p.eof() && p.source[p.pos] != ':' && p.source[p.pos] != '=' {
		p.pos++
	}
	key := strings.TrimSpace(p.source[start:p.pos])
	if key == "" {
		return "", errors.New("object key is missing")
	}
	quoted, _ := json.Marshal(key)
	return string(quoted), nil
}

func (p *jsonRepairParser) parseString(asKey bool) (string, error) {
	if p.eof() || (p.source[p.pos] != '"' && p.source[p.pos] != '\'') {
		return "", errors.New("string must start with a quote")
	}
	quote := p.source[p.pos]
	p.pos++
	var content strings.Builder
	for !p.eof() {
		ch := p.source[p.pos]
		if ch == quote {
			if asKey || p.likelyStringEnd(p.pos+1) {
				p.pos++
				return `"` + content.String() + `"`, nil
			}
			// An unescaped quote in an English sentence is treated as text.
			content.WriteString(`\"`)
			p.pos++
			continue
		}
		if quote == '\'' && ch == '"' {
			content.WriteString(`\"`)
			p.pos++
			continue
		}
		if ch == '\\' {
			if p.pos+1 >= len(p.source) {
				content.WriteString(`\\`)
				p.pos++
				continue
			}
			next := p.source[p.pos+1]
			if quote == '\'' && next == '\'' {
				content.WriteByte('\'')
				p.pos += 2
				continue
			}
			if strings.ContainsRune(`"\\/bfnrt`, rune(next)) {
				content.WriteByte('\\')
				content.WriteByte(next)
				p.pos += 2
				continue
			}
			if next == 'u' && p.pos+5 < len(p.source) && isHex4(p.source[p.pos+2:p.pos+6]) {
				content.WriteString(p.source[p.pos : p.pos+6])
				p.pos += 6
				continue
			}
			// Preserve an invalid escape as a literal backslash sequence.
			content.WriteString(`\\`)
			p.pos++
			continue
		}
		if ch < 0x20 {
			switch ch {
			case '\n':
				content.WriteString(`\n`)
			case '\r':
				content.WriteString(`\r`)
			case '\t':
				content.WriteString(`\t`)
			default:
				content.WriteString(fmt.Sprintf(`\u%04x`, ch))
			}
			p.pos++
			continue
		}
		r, size := utf8.DecodeRuneInString(p.source[p.pos:])
		if r == utf8.RuneError && size == 1 {
			content.WriteString(`\ufffd`)
		} else {
			content.WriteRune(r)
		}
		p.pos += size
	}
	// A truncated response can still be imported if the schema is complete.
	return `"` + content.String() + `"`, nil
}

func (p *jsonRepairParser) likelyStringEnd(after int) bool {
	// Two adjacent quotes are commonly a quoted phrase inside a value, for
	// example: "A quote: "Really?"". Treat the first one as text and let the
	// second one close the outer JSON string. A quote separated by whitespace
	// still indicates a missing comma between two JSON tokens.
	if after < len(p.source) && (p.source[after] == '"' || p.source[after] == '\'') {
		return false
	}
	i := after
	for i < len(p.source) {
		r, size := utf8.DecodeRuneInString(p.source[i:])
		if !unicode.IsSpace(r) {
			break
		}
		i += size
	}
	if i >= len(p.source) {
		return true
	}
	switch p.source[i] {
	case ',', '}', ']', ':', '"', '\'', '{', '[':
		return true
	default:
		return false
	}
}

func (p *jsonRepairParser) parseBareValue() (string, error) {
	p.skipSpace()
	start := p.pos
	if p.eof() {
		return "", errors.New("value is missing")
	}
	first := p.source[p.pos]
	if first == '-' || first == '+' || (first >= '0' && first <= '9') {
		for !p.eof() && strings.ContainsRune("0123456789+-.eE", rune(p.source[p.pos])) {
			p.pos++
		}
		token := p.source[start:p.pos]
		if json.Valid([]byte(token)) {
			return token, nil
		}
	}
	for !p.eof() {
		ch := p.source[p.pos]
		if ch == ',' || ch == '}' || ch == ']' || ch == ';' {
			break
		}
		p.pos++
	}
	token := strings.TrimSpace(p.source[start:p.pos])
	if token == "" {
		return "", errors.New("value is missing")
	}
	switch strings.ToLower(token) {
	case "true", "false", "null":
		return strings.ToLower(token), nil
	case "undefined", "nan", "infinity", "+infinity", "-infinity":
		return "null", nil
	}
	quoted, _ := json.Marshal(token)
	return string(quoted), nil
}

func (p *jsonRepairParser) canStartKey() bool {
	p.skipSpace()
	if p.eof() {
		return false
	}
	ch := p.source[p.pos]
	return ch == '"' || ch == '\'' || ch == '_' || ch == '$' ||
		(ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func (p *jsonRepairParser) canStartValue() bool {
	p.skipSpace()
	if p.eof() {
		return false
	}
	ch := p.source[p.pos]
	return ch == '{' || ch == '[' || ch == '"' || ch == '\'' || ch == '-' || ch == '+' ||
		(ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isHex4(s string) bool {
	if len(s) != 4 {
		return false
	}
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

// CleanJSON is kept as the compatibility entry point used by all importers.
// If a response is too damaged to repair, return a trimmed candidate so the
// normal JSON error still gives the user a useful failure instead of hiding it.
func CleanJSON(raw string) string {
	if repaired, err := RepairJSON(raw); err == nil {
		return repaired
	}
	v := strings.TrimSpace(raw)
	if i := strings.Index(v, "{"); i >= 0 {
		v = v[i:]
	}
	if j := strings.LastIndex(v, "}"); j >= 0 {
		v = v[:j+1]
	}
	return strings.TrimSpace(v)
}
