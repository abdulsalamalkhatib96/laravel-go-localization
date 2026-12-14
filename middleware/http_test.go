package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
)

func TestParallelRequestsAndHeaders(t *testing.T) {
	c, err := i18n.Load(os.DirFS("../testdata/lang"), i18n.Config{Default: "en", Supported: []string{"en", "ar"}})
	if err != nil {
		t.Fatal(err)
	}
	m, err := New(Options{Snapshot: func() *i18n.Catalog { return c }, PublicHeaderOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	h := m(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, err := i18n.T(r.Context(), "orders.greeting", i18n.Params{"name": "Ali"})
		if err != nil {
			t.Error(err)
		}
		_, _ = w.Write([]byte(s))
	}))
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			locale, want := "en", "Hello, Ali"
			if i%2 == 0 {
				locale, want = "ar", "مرحباً، Ali"
			}
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Set("Accept-Language", locale)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Body.String() != want || w.Header().Get("Content-Language") != locale || w.Header().Get("Vary") != "Accept-Language" {
				t.Errorf("locale leaked: %s %q %v", locale, w.Body.String(), w.Header())
			}
		}()
	}
	wg.Wait()
	private, err := New(Options{
		Snapshot:         func() *i18n.Catalog { return c },
		Preference:       func(*http.Request) string { return "ar" },
		PublicHeaderOnly: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	private(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal(w.Header())
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Accept-Language", "*;q=0")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotAcceptable || w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal(w.Code, w.Header())
	}
}
