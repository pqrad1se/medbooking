package handler

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())

	// в details отдаём имя поля как в JSON, а не как в Go
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})

	_ = v.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
		return strings.TrimSpace(fl.Field().String()) != ""
	})
	_ = v.RegisterValidation("money", func(fl validator.FieldLevel) bool {
		cents := fl.Field().Float() * 100
		return math.Abs(cents-math.Round(cents)) < 1e-6
	})
	return v
}

func validateStruct(s any) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}
	var fieldErrs validator.ValidationErrors
	if !errors.As(err, &fieldErrs) {
		return err
	}
	details := make([]FieldIssue, 0, len(fieldErrs))
	for _, fe := range fieldErrs {
		details = append(details, FieldIssue{Field: fe.Field(), Issue: issueText(fe)})
	}
	return &validationError{details: details}
}

func issueText(fe validator.FieldError) string {
	isString := fe.Kind() == reflect.String
	switch fe.Tag() {
	case "required":
		return "is required"
	case "notblank":
		return "must not be blank"
	case "min":
		if isString {
			return "length must be at least " + fe.Param()
		}
		return "must be greater than or equal to " + fe.Param()
	case "max":
		if isString {
			return "length must be at most " + fe.Param()
		}
		return "must be less than or equal to " + fe.Param()
	case "gte":
		return "must be greater than or equal to " + fe.Param()
	case "lte":
		return "must be less than or equal to " + fe.Param()
	case "uuid":
		return "must be a valid UUID"
	case "money":
		return "must have at most 2 decimal places"
	case "gtfield":
		return "must be later than " + strings.ToLower(fe.Param()[:1]) + fe.Param()[1:]
	}
	return "is invalid (" + fe.Tag() + ")"
}

func pathID(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		return "", fieldError("id", "must be a valid UUID")
	}
	return id, nil
}

type pageQuery struct {
	Limit  int `json:"limit" validate:"min=1,max=100"`
	Offset int `json:"offset" validate:"min=0"`
}

func parsePage(r *http.Request) (pageQuery, error) {
	page := pageQuery{Limit: 20}
	var issues []FieldIssue

	q := r.URL.Query()
	for name, dst := range map[string]*int{"limit": &page.Limit, "offset": &page.Offset} {
		s := q.Get(name)
		if s == "" {
			continue
		}
		v, err := strconv.Atoi(s)
		if err != nil {
			issues = append(issues, FieldIssue{Field: name, Issue: "must be an integer"})
			continue
		}
		*dst = v
	}
	if len(issues) > 0 {
		return page, &validationError{details: issues}
	}
	return page, validateStruct(page)
}

func parseTime(q, field string, issues *[]FieldIssue) time.Time {
	if q == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, q)
	if err != nil {
		*issues = append(*issues, FieldIssue{Field: field, Issue: fmt.Sprintf("must be RFC3339 date-time, got %q", q)})
	}
	return t
}
