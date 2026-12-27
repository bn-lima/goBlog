package validator

import (
	"errors"
	"reflect"
	"strings"

	v10 "github.com/go-playground/validator/v10"
)

var messages = map[string]string{
	"username.required":         "username is required",
	"username.max":              "username must be at most 150 characters",
	"username.min":              "username must have at least 10 characters",
	"email.email":               "invalid email address",
	"email.required":            "email is required",
	"password.required":         "password is required",
	"password.min":              "password must have at least 8 characters",
	"password.max":              "password must be at most 72 characters",
	"confirm_password.required": "confirm_password is required",
	"confirm_password.eqfield":  "passwords do not match",
	"refresh_token.required":    "refresh_token is required",
	"title.required":            "title is required",
	"title.max":                 "title must be at most 150 characters",
	"content.required":          "content is required",
	"content.max":               "content must be at most 500 characters",
}

var validate = func() *v10.Validate {
	validate := v10.New()

	validate.RegisterTagNameFunc(func(f reflect.StructField) string {
		return strings.Split(f.Tag.Get("json"), ",")[0]
	})

	return validate
}()

func Validate(s any) map[string]string {

	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var problems v10.ValidationErrors

	if !errors.As(err, &problems) {
		return map[string]string{
			"error": "invalid request",
		}
	}

	result := map[string]string{}
	for _, p := range problems {
		key := p.Field() + "." + p.Tag()

		if message, ok := messages[key]; ok {
			result[p.Field()] = message
		} else {
			result[p.Field()] = "invalid value"
		}
	}

	return result
}
