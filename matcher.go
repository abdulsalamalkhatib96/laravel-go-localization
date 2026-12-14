package localization

import (
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/language"
)

type preference struct {
	name  string
	tag   language.Tag
	q     int
	spec  int
	order int
}

func parseHeaderLimit(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 16384 {
		return 0, ErrConfig
	}
	return n, nil
}

// quality parses RFC 9110 q-values as exact thousandths.
func quality(s string) (int, bool) {
	whole, frac, dot := strings.Cut(s, ".")
	if whole != "0" && whole != "1" {
		return 0, false
	}
	if !dot {
		if whole == "1" {
			return 1000, true
		}
		return 0, true
	}
	if len(frac) > 3 {
		return 0, false
	}
	n := 0
	for _, c := range frac {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	if whole == "1" {
		return 1000, n == 0
	}
	for i := len(frac); i < 3; i++ {
		n *= 10
	}
	return n, true
}

func preferences(h string) []preference {
	var out []preference
	seen := make(map[string]bool)
	for i, item := range strings.Split(h, ",") {
		parts := strings.Split(item, ";")
		if len(parts) > 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		p := preference{q: 1000, order: i, name: "*"}
		if name != "*" {
			t, err := ParseLocale(name)
			if err != nil {
				continue
			}
			p.tag, p.name = t, strings.ToLower(t.String())
			p.spec = strings.Count(p.name, "-") + 1
		}
		if len(parts) == 2 {
			k, v, ok := strings.Cut(strings.TrimSpace(parts[1]), "=")
			if !ok || !strings.EqualFold(strings.TrimSpace(k), "q") {
				continue
			}
			p.q, ok = quality(strings.TrimSpace(v))
			if !ok {
				continue
			}
		}
		if !seen[p.name] {
			seen[p.name] = true
			out = append(out, p)
		}
	}
	return out
}

func bestDirect(ps []preference, t language.Tag) (preference, bool) {
	name := strings.ToLower(t.String())
	var best preference
	found := false
	for _, p := range ps {
		if p.name == "*" || p.name == name || strings.HasPrefix(name, p.name+"-") {
			if !found || p.spec > best.spec {
				best, found = p, true
			}
		}
	}
	return best, found
}

// Resolve selects only configured locales. A trusted user/route/cookie locale
// must be supplied by the application; untrusted query parameters are ignored.
func (c *Catalog) Resolve(trusted string, header string) (language.Tag, error) {
	if len(header) > c.cfg.max || strings.Count(header, ",") >= 64 {
		return language.Und, ErrHeader
	}
	if trusted != "" {
		if t, err := ParseLocale(trusted); err == nil && c.Supports(t) {
			return t, nil
		}
	}
	ps := preferences(header)
	type directMatch struct {
		p  preference
		ok bool
	}
	direct := make([]directMatch, len(c.cfg.tags))
	for i, t := range c.cfg.tags {
		direct[i].p, direct[i].ok = bestDirect(ps, t)
	}
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].q > ps[j].q })
	for _, p := range ps {
		if p.q == 0 {
			continue
		}
		var candidates []language.Tag
		for i, t := range c.cfg.tags {
			d, ok := direct[i].p, direct[i].ok
			if ok && d.q != p.q && (d.spec >= p.spec || d.spec > 0) {
				continue
			}
			if p.name != "*" && base(p.tag) != base(t) {
				continue
			}
			candidates = append(candidates, t)
		}
		if len(candidates) == 0 {
			continue
		}
		if p.name == "*" {
			return candidates[0], nil
		}
		_, index, confidence := language.NewMatcher(candidates).Match(p.tag)
		if confidence != language.No {
			return candidates[index], nil
		}
	}
	// Best effort default when all requested languages are unsupported or
	// malformed, but never return an explicitly excluded locale.
	for i, t := range c.cfg.tags {
		if d, ok := direct[i].p, direct[i].ok; !ok || d.q > 0 {
			return t, nil
		}
	}
	return language.Und, ErrNotAcceptable
}

// ResolveHeaders enforces the configured aggregate byte limit before joining
// multiple HTTP Accept-Language field values.
func (c *Catalog) ResolveHeaders(trusted string, headers []string) (language.Tag, error) {
	if len(headers) > 64 {
		return language.Und, ErrHeader
	}
	size := 0
	for i, h := range headers {
		if i > 0 {
			size++
		}
		if len(h) > c.cfg.max-size {
			return language.Und, ErrHeader
		}
		size += len(h)
	}
	return c.Resolve(trusted, strings.Join(headers, ","))
}
