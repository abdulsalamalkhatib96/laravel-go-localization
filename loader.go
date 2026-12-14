package localization

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/language"
)

type entry struct {
	text  pattern
	forms map[string]pattern
	sig   string
}

func (e entry) plural() bool { return e.forms != nil }

func object(data []byte, limit int, visit func(string, json.RawMessage) error) error {
	d := json.NewDecoder(bytes.NewReader(data))
	t, err := d.Token()
	if err != nil || t != json.Delim('{') {
		return ErrCatalog
	}
	seen := make(map[string]bool)
	for d.More() {
		t, err := d.Token()
		if err != nil {
			return ErrCatalog
		}
		k, ok := t.(string)
		if !ok || seen[k] || len(seen) >= limit {
			return ErrCatalog
		}
		seen[k] = true
		var raw json.RawMessage
		if err := d.Decode(&raw); err != nil {
			return ErrCatalog
		}
		if err := visit(k, raw); err != nil {
			return err
		}
	}
	if t, err = d.Token(); err != nil || t != json.Delim('}') {
		return ErrCatalog
	}
	if _, err := d.Token(); err != io.EOF {
		return ErrCatalog
	}
	return nil
}

func textPattern(raw json.RawMessage) (pattern, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '"' {
		return pattern{}, ErrCatalog
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return pattern{}, ErrCatalog
	}
	return compilePattern(s)
}

func parseEntry(t language.Tag, raw json.RawMessage) (entry, error) {
	var e entry
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return e, ErrCatalog
	}
	if raw[0] == '"' {
		p, err := textPattern(raw)
		e.text, e.sig = p, p.signature(false)
		return e, err
	}
	if raw[0] != '{' {
		return e, ErrCatalog
	}
	allowed := make(map[string]bool)
	for _, name := range categories(t) {
		allowed[name] = true
	}
	e.forms = make(map[string]pattern)
	err := object(raw, len(allowed), func(k string, v json.RawMessage) error {
		if !allowed[k] {
			return ErrCatalog
		}
		p, err := textPattern(v)
		if err != nil {
			return err
		}
		sig := p.signature(true)
		if len(e.forms) > 0 && sig != e.sig {
			return ErrCatalog
		}
		e.forms[k], e.sig = p, sig
		return nil
	})
	// Require all supported cardinal categories, not just an "other" escape.
	if err != nil || len(e.forms) != len(allowed) {
		return entry{}, ErrCatalog
	}
	return e, nil
}

func readCatalog(ctx context.Context, fsys fs.FS, t language.Tag) (map[string]entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, err := fsys.Open(t.String() + ".json")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxCatalogSize {
		return nil, ErrCatalog
	}
	data, err := io.ReadAll(io.LimitReader(f, maxCatalogSize+1))
	if err != nil || len(data) > maxCatalogSize || !utf8.Valid(data) {
		return nil, ErrCatalog
	}
	m := make(map[string]entry)
	err = object(data, maxKeys, func(k string, raw json.RawMessage) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !keySyntax.MatchString(k) {
			return ErrCatalog
		}
		e, err := parseEntry(t, raw)
		if err != nil {
			return err
		}
		m[k] = e
		return nil
	})
	return m, err
}

// inspect accepts a flat, developer-controlled filesystem root. The caller
// must use embed.FS, a trusted FS or a traversal-resistant os.Root.FS.
// A generic fs.FS cannot guarantee confinement against a malicious FS.
func inspect(fsys fs.FS, s settings, overlay bool) (map[string]bool, error) {
	f, err := fsys.Open(".")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dir, ok := f.(fs.ReadDirFile)
	if !ok {
		return nil, ErrCatalog
	}
	var list []fs.DirEntry
	for {
		batch, err := dir.ReadDir(maxLocales + 1 - len(list))
		list = append(list, batch...)
		if len(list) > maxLocales {
			return nil, ErrCatalog
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(batch) == 0 {
			return nil, ErrCatalog
		}
	}
	found := make(map[string]bool)
	for _, de := range list {
		name := de.Name()
		tag, ok := strings.CutSuffix(name, ".json")
		if !ok || de.IsDir() || !de.Type().IsRegular() {
			return nil, ErrCatalog
		}
		if _, ok := s.byName[tag]; !ok {
			return nil, ErrCatalog
		}
		found[tag] = true
	}
	if !overlay && len(found) != len(s.tags) {
		return nil, ErrCatalog
	}
	return found, nil
}

func Load(fsys fs.FS, cfg Config) (*Catalog, error) {
	return LoadContext(context.Background(), fsys, cfg)
}

func LoadContext(ctx context.Context, fsys fs.FS, cfg Config) (*Catalog, error) {
	s, err := normalize(cfg)
	if err != nil {
		return nil, err
	}
	if fsys == nil {
		return nil, ErrConfig
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if _, err := inspect(fsys, s, false); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCatalog, err)
	}
	c := &Catalog{cfg: s, messages: make(map[string]map[string]entry)}
	for _, t := range s.tags {
		m, err := readCatalog(ctx, fsys, t)
		if err != nil {
			return nil, fmt.Errorf("%w: locale %s: %w", ErrCatalog, t, err)
		}
		c.messages[t.String()] = m
	}
	if err := c.validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c, nil
}
