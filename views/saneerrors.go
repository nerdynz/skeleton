package views

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

type SaneError struct {
	Message     string
	FieldErrors map[string]string
	HasErrors   bool
}

func ToSaneErrors(err error) *SaneError {
	verrs, ok := err.(validator.ValidationErrors)
	if !ok {
		return &SaneError{
			HasErrors: true,
			Message:   "Failed to validate",
		}
	}

	if len(verrs) == 0 {
		return &SaneError{
			HasErrors: false,
		}
	}

	errs := make(map[string]string)
	for _, verr := range verrs {
		errMsg := verr.Error()
		errs[strings.TrimSpace(verr.Field())] = errMsg
	}

	return &SaneError{
		HasErrors:   true,
		Message:     "Failed to validate",
		FieldErrors: errs,
	}
}

func (s *SaneError) HasError(field string) bool {
	msg, ok := s.FieldErrors[field]
	return ok && msg != ""
}

func (s *SaneError) ErrorMessage(field string) string {
	msg, ok := s.FieldErrors[field]
	if !ok || msg == "" {
		return ""
	}
	return msg
}
