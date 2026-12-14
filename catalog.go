package localization

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"sort"
	"sync"
	"sync/atomic"

	"golang.org/x/text/language"
)

type Translator interface {
	T(locale language.Tag, key string, args Params) (string, error)
	Plural(locale language.Tag, key string, count Number, args Params) (string, error)
}

// Catalog is an immutable snapshot. No lookups touch disk or mutate maps.
type Catalog struct {
	cfg      settings
	messages map[string]map[string]entry
}

var _ Translator = (*Catalog)(nil)

func (c *Catalog) Default() language.Tag { return c.cfg.def }

func (c *Catalog) Tags() []language.Tag {
	return append([]language.Tag(nil), c.cfg.tags...)
}

func (c *Catalog) Supports(t language.Tag) bool {
	_, ok := c.cfg.byName[t.String()]
	return ok
}

func (c *Catalog) validate() error {
	known := make(map[string]entry)
	for _, t := range c.cfg.tags {
		for k, e := range c.messages[t.String()] {
			if p, ok := known[k]; ok && (p.sig != e.sig || p.plural() != e.plural()) {
				return fmt.Errorf("%w: incompatible message schema", ErrCatalog)
			}
			known[k] = e
		}
	}
	return nil
}

func (c *Catalog) lookup(t language.Tag, key string) (entry, language.Tag, error) {
	if !keySyntax.MatchString(key) {
		return entry{}, language.Und, ErrMissingKey
	}
	if t == language.Und {
		t = c.cfg.def
	}
	// Exact locale and configured parents first. A fixed fallback/default
	// chain has no recursive configuration or cycles.
	seen := make(map[language.Tag]bool)
	try := func(candidate language.Tag) (entry, bool) {
		if seen[candidate] {
			return entry{}, false
		}
		seen[candidate] = true
		e, ok := c.messages[candidate.String()][key]
		return e, ok
	}
	for x := t; x != language.Und; x = x.Parent() {
		if e, ok := try(x); ok {
			return e, x, nil
		}
	}
	for _, x := range []language.Tag{c.cfg.fallback, c.cfg.def} {
		if e, ok := try(x); ok {
			return e, x, nil
		}
	}
	return entry{}, language.Und, ErrMissingKey
}

func (c *Catalog) T(t language.Tag, key string, args Params) (string, error) {
	e, _, err := c.lookup(t, key)
	if err != nil {
		return "", err
	}
	if e.plural() {
		return "", ErrMessageKind
	}
	return e.text.render(args, nil)
}

func (c *Catalog) Plural(t language.Tag, key string, count Number, args Params) (string, error) {
	if _, ok := args["count"]; ok {
		return "", ErrArgument
	}
	e, actual, err := c.lookup(t, key)
	if err != nil {
		return "", err
	}
	if !e.plural() {
		return "", ErrMessageKind
	}
	form, err := Category(actual, count)
	if err != nil {
		return "", err
	}
	return e.forms[form].render(args, &count)
}

// TextOrKey only suppresses missing-key errors; malformed arguments stay errors.
func TextOrKey(tr Translator, t language.Tag, key string, args Params) (string, error) {
	s, err := tr.T(t, key, args)
	if errors.Is(err, ErrMissingKey) && keySyntax.MatchString(key) {
		return key, nil
	}
	return s, err
}

func (c *Catalog) Keys(t language.Tag) []string {
	var out []string
	for k := range c.messages[t.String()] {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

type Issue struct {
	Locale string
	Key    string
	Kind   string
}

// Lint reports missing and extra keys relative to the default catalog.
func (c *Catalog) Lint() []Issue {
	var issues []Issue
	ref := c.messages[c.cfg.def.String()]
	for _, t := range c.cfg.tags {
		m := c.messages[t.String()]
		for k := range ref {
			if _, ok := m[k]; !ok {
				issues = append(issues, Issue{t.String(), k, "missing"})
			}
		}
		for k := range m {
			if _, ok := ref[k]; !ok {
				issues = append(issues, Issue{t.String(), k, "extra"})
			}
		}
	}
	sort.Slice(issues, func(i, j int) bool {
		a, b := issues[i], issues[j]
		if a.Locale != b.Locale {
			return a.Locale < b.Locale
		}
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		return a.Kind < b.Kind
	})
	return issues
}

// Overlay builds a new snapshot from a trusted partial filesystem. New
// message keys are rejected; overlays can only change existing schemas.
func (c *Catalog) Overlay(ctx context.Context, fsys fs.FS) (*Catalog, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if fsys == nil {
		return nil, ErrConfig
	}
	found, err := inspect(fsys, c.cfg, true)
	if err != nil {
		return nil, err
	}
	next := &Catalog{cfg: c.cfg, messages: maps.Clone(c.messages)}
	for _, t := range c.cfg.tags {
		if !found[t.String()] {
			continue
		}
		m, err := readCatalog(ctx, fsys, t)
		if err != nil {
			return nil, err
		}
		copy := maps.Clone(c.messages[t.String()])
		for k, e := range m {
			old, ok := copy[k]
			if !ok || old.sig != e.sig || old.plural() != e.plural() {
				return nil, ErrCatalog
			}
			copy[k] = e
		}
		next.messages[t.String()] = copy
	}
	if err := next.validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return next, nil
}

// Store serializes reloads and atomically publishes only fully validated
// catalogs. Capture Snapshot once per request to avoid mixed revisions.
type Store struct {
	mu  sync.Mutex
	ptr atomic.Pointer[Catalog]
}

func NewStore(initial *Catalog) (*Store, error) {
	if initial == nil {
		return nil, ErrConfig
	}
	s := new(Store)
	s.ptr.Store(initial)
	return s, nil
}

func (s *Store) Snapshot() *Catalog { return s.ptr.Load() }

func (s *Store) Reload(ctx context.Context, fsys fs.FS, cfg Config) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next, err := LoadContext(ctx, fsys, cfg)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.ptr.Store(next)
	return nil
}

func (s *Store) T(t language.Tag, key string, args Params) (string, error) {
	c := s.Snapshot()
	if c == nil {
		return "", ErrConfig
	}
	return c.T(t, key, args)
}

func (s *Store) Plural(t language.Tag, key string, n Number, args Params) (string, error) {
	c := s.Snapshot()
	if c == nil {
		return "", ErrConfig
	}
	return c.Plural(t, key, n, args)
}

// TenantSet is an immutable bounded registry. Tenant identity must be
// authenticated by the host, never inferred from an arbitrary request field.
type TenantSet struct {
	items map[string]*Catalog
}

func NewTenantSet(items map[string]*Catalog) (*TenantSet, error) {
	if len(items) > 128 {
		return nil, ErrConfig
	}
	for id, c := range items {
		if !keySyntax.MatchString(id) || c == nil {
			return nil, ErrConfig
		}
	}
	return &TenantSet{items: maps.Clone(items)}, nil
}

func (s *TenantSet) Catalog(id string) (*Catalog, bool) {
	if !keySyntax.MatchString(id) {
		return nil, false
	}
	c, ok := s.items[id]
	return c, ok
}
