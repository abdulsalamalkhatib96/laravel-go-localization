package smoke

import (
	"context"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"
)

type probe struct{}

func (probe) Register(r *laravel.Registrar) error {
	r.Services(&probe{})
	return nil
}

var _ laravel.Package = probe{}

func TestCleanApplication(t *testing.T) {
	_ = laraveltest.New(t, laravel.Options{Packages: []laravel.Package{probe{}}})
	// These are compile-time contracts checked against the tagged module.
	var _ func(context.Context) *probe = laravel.ServicesOf[*probe]
	var _ func(*web.Request, context.Context) *web.Request = (*web.Request).WithContext
}
