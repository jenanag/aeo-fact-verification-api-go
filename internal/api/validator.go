package api

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"

	"aeo-fact-verification-api-go/internal/domain"
)

var (
	iso639Re  = regexp.MustCompile(`^[a-z]{2}$`)
	iso3166Re = regexp.MustCompile(`^[A-Z]{2}$`)
)

type RequestValidator struct {
	validator *validator.Validate
}

func NewRequestValidator() (*RequestValidator, error) {
	v := validator.New(validator.WithRequiredStructEnabled())
	if err := v.RegisterValidation("iso639_1_basic", func(fl validator.FieldLevel) bool {
		return iso639Re.MatchString(fl.Field().String())
	}); err != nil {
		return nil, err
	}
	if err := v.RegisterValidation("iso3166_1_alpha2_basic", func(fl validator.FieldLevel) bool {
		return iso3166Re.MatchString(fl.Field().String())
	}); err != nil {
		return nil, err
	}
	return &RequestValidator{validator: v}, nil
}

func (rv *RequestValidator) Validate(req domain.VerifyRequest) []domain.FieldError {
	if err := rv.validator.Struct(req); err != nil {
		var fields []domain.FieldError
		for _, fieldErr := range err.(validator.ValidationErrors) {
			field := jsonFieldName(fieldErr.StructField())
			fields = append(fields, domain.FieldError{Field: field, Message: validationMessage(field, fieldErr)})
		}
		return fields
	}
	return nil
}

func jsonFieldName(structField string) string {
	switch structField {
	case "APIKey":
		return "api_key"
	case "MaxSources":
		return "max_sources"
	default:
		var b strings.Builder
		for i, r := range structField {
			if i > 0 && r >= 'A' && r <= 'Z' {
				b.WriteByte('_')
			}
			b.WriteRune(r)
		}
		return strings.ToLower(b.String())
	}
}

func validationMessage(field string, err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, err.Param())
	case "gte":
		return fmt.Sprintf("%s must be at least %s", field, err.Param())
	case "lte":
		return fmt.Sprintf("%s must be at most %s", field, err.Param())
	case "iso639_1_basic":
		return fmt.Sprintf("%s must be ISO 639-1", field)
	case "iso3166_1_alpha2_basic":
		return fmt.Sprintf("%s must be ISO 3166-1 alpha-2", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
