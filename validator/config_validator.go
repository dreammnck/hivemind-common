package validator

import (
	"log"
	"log/slog"

	"github.com/go-playground/validator/v10"
)

// Validate validates config and returns an error instead of exiting the process.
// Use this in libraries to avoid log.Fatal in constructors.
func Validate(i any) error {
	return validator.New().Struct(i)
}

// must validate only config
// Don't use for validate Request
func MustValid(i any) {
	if err := Validate(i); err != nil {
		log.Fatal(err.Error(), slog.String("tag", "init configs"))
	}
}
