package localization

import (
	"context"
	"fmt"
)

// Violation is the application-provided machine-readable rule and parameters.
// Never recover the rule by matching an upstream English error message.
type Violation struct {
	Field string
	Key   string
	Args  Params
}

type ValidationResponse struct {
	Message string              `json:"message"`
	Errors  map[string][]string `json:"errors"`
}

// FormatValidation creates a transport-neutral 422 response payload. The
// caller chooses the HTTP status and JSON encoder. Field identifiers remain
// unchanged; only known translation keys are translated.
func FormatValidation(ctx context.Context, summaryKey string, violations []Violation) (ValidationResponse, error) {
	out := ValidationResponse{Errors: make(map[string][]string)}
	if len(violations) > 256 {
		return out, ErrArgument
	}
	var err error
	out.Message, err = T(ctx, summaryKey, nil)
	if err != nil {
		return ValidationResponse{}, err
	}
	size := len(out.Message)
	for _, v := range violations {
		if len(v.Field) == 0 || len(v.Field) > 256 {
			return ValidationResponse{}, ErrArgument
		}
		s, err := T(ctx, v.Key, v.Args)
		if err != nil {
			return ValidationResponse{}, fmt.Errorf("validation translation: %w", err)
		}
		size += len(v.Field) + len(s)
		if size > 256<<10 {
			return ValidationResponse{}, ErrArgument
		}
		out.Errors[v.Field] = append(out.Errors[v.Field], s)
	}
	return out, nil
}
