package laravel

import (
	"context"
	"net/http"

	i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
	"go.laravel.com/web"
)

// Validation creates an explicit native Laravel JSON 422 response from
// machine-readable violations. Laravel v0.3.0's final web.InputError contains
// rendered messages rather than the original rule identifiers; this adapter
// never guesses identifiers by parsing those messages.
func Validation(ctx context.Context, summaryKey string, violations []i18n.Violation) *web.Response {
	if _, ok := i18n.From(ctx); !ok {
		ctx = i18n.WithTranslator(ctx, From(ctx).Snapshot())
	}
	payload, err := i18n.FormatValidation(ctx, summaryKey, violations)
	if err != nil {
		return unavailable()
	}
	return web.JSON(payload).WithStatus(http.StatusUnprocessableEntity).
		WithHeader("Cache-Control", "private, no-store")
}
