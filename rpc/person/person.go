package person

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/nerdynz/skeleton/rpc/access"
)

func (h *PersonHelper) selectFrom() string {
	fields := make([]string, 0)
	for _, f := range h.fieldNames() {
		if strings.HasPrefix(f, "date_") {
			f = f + "::text"
		}
		fields = append(fields, f)
	}
	return `
	SELECT
		` + strings.Join(fields, ", ") + `
	FROM
		person
	`
}

func (h *PersonHelper) fieldNames() []string {
	return []string{"person_ulid", "site_ulid", "date_created", "date_modified", "name", "username", "email", "phone", "role", "initials", "password"}
}

func (h *PersonHelper) orderBy() string {
	return "date_created, date_modified"
}

func (h *PersonHelper) beforeSave(record *Person) (err error) {
	if record.DateCreated == "" {
		record.DateCreated = time.Now().Format(time.RFC3339)
	}
	record.DateModified = time.Now().Format(time.RFC3339)

	// never store a plain text password (see access/password.go)
	if record.Password, err = access.HashPassword(record.Password); err != nil {
		return err
	}

	validationErr := h.validate(record)
	if validationErr != nil {
		return validationErr
	}
	return err
}

func (h *PersonHelper) Save(ctx context.Context, record *Person) error {
	return h.save(ctx, record)
}

func (h *PersonHelper) SaveMany(ctx context.Context, records []*Person) error {
	for _, record := range records {
		err := h.save(ctx, record)
		if err != nil {
			return err
		}
	}
	return nil
}

func (h *PersonHelper) afterSave(record *Person) (err error) {
	return err
}

func (h *PersonHelper) validate(record *Person) (err error) {
	validationErrors := h.validator.Struct(record)
	if validationErrors != nil {
		errMessage := ""
		for _, err := range err.(validator.ValidationErrors) {
			errMessage += err.Kind().String() + " validation Error on field " + err.Field()
		}
		if errMessage != "" {
			err = errors.New(errMessage)
		}
	}

	return err
}
