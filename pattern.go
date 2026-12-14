package localization

import (
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Params map[string]any

type token struct {
	text string
	arg  bool
}

type pattern struct {
	tokens []token
	names  []string
}

func compilePattern(s string) (pattern, error) {
	var p pattern
	if len(s) > maxPattern || !utf8.ValidString(s) {
		return p, ErrCatalog
	}
	var literal strings.Builder
	names := make(map[string]bool)
	flush := func() {
		if literal.Len() != 0 {
			p.tokens = append(p.tokens, token{text: literal.String()})
			literal.Reset()
		}
	}
	for i := 0; i < len(s); {
		switch s[i] {
		case '{':
			if i+1 < len(s) && s[i+1] == '{' {
				literal.WriteByte('{')
				i += 2
				continue
			}
			j := strings.IndexByte(s[i+1:], '}')
			if j < 0 {
				return p, ErrCatalog
			}
			name := s[i+1 : i+1+j]
			if !argSyntax.MatchString(name) {
				return p, ErrCatalog
			}
			flush()
			p.tokens = append(p.tokens, token{text: name, arg: true})
			names[name] = true
			i += j + 2
		case '}':
			if i+1 >= len(s) || s[i+1] != '}' {
				return p, ErrCatalog
			}
			literal.WriteByte('}')
			i += 2
		default:
			literal.WriteByte(s[i])
			i++
		}
		if len(p.tokens) > 256 || len(names) > maxParams {
			return p, ErrCatalog
		}
	}
	flush()
	for n := range names {
		p.names = append(p.names, n)
	}
	sort.Strings(p.names)
	return p, nil
}

func (p pattern) signature(plural bool) string {
	var names []string
	for _, n := range p.names {
		if !plural || n != "count" {
			names = append(names, n)
		}
	}
	return strings.Join(names, ",")
}

// value accepts only the listed concrete primitive types. In particular,
// fmt.Stringer, error, fmt.Formatter, pointers and reflection are not invoked.
func value(v any) (string, error) {
	var s string
	switch x := v.(type) {
	case string:
		s = x
	case bool:
		s = strconv.FormatBool(x)
	case int:
		s = strconv.Itoa(x)
	case int64:
		s = strconv.FormatInt(x, 10)
	case uint64:
		s = strconv.FormatUint(x, 10)
	case Number:
		s = x.raw
		if s == "" {
			return "", ErrArgument
		}
	default:
		return "", ErrArgument
	}
	if len(s) > maxPattern || !utf8.ValidString(s) {
		return "", ErrArgument
	}
	return s, nil
}

func (p pattern) render(args Params, count *Number) (string, error) {
	if len(args) > maxParams {
		return "", ErrArgument
	}
	var b strings.Builder
	for _, t := range p.tokens {
		s := t.text
		if t.arg {
			if count != nil && t.text == "count" {
				s = count.raw
			} else {
				v, ok := args[t.text]
				if !ok {
					return "", ErrArgument
				}
				var err error
				s, err = value(v)
				if err != nil {
					return "", err
				}
			}
		}
		if len(s) > maxOutput-b.Len() {
			return "", ErrArgument
		}
		b.WriteString(s)
	}
	return b.String(), nil
}
