package request

import (
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"financial-management-service/internal/platform/apperror"
)

func UseJSONFieldNames() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		for _, tag := range []string{"json", "form"} {
			name := strings.Split(field.Tag.Get(tag), ",")[0]
			if name != "" && name != "-" {
				return name
			}
		}
		return field.Name
	})
}

func describe(err error) *apperror.Error {
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) && len(validationErrors) > 0 {
		fe := validationErrors[0]
		key, param := ruleMessage(fe)
		return apperror.Validation(key).With("field", fe.Field()).With("param", param)
	}
	if errors.Is(err, io.EOF) {
		return apperror.Validation("input.body_required")
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return apperror.TooLarge("input.too_large").With("max", tooLarge.Limit/1024)
	}
	return apperror.Validation("input.malformed")
}

func ruleMessage(fe validator.FieldError) (key, param string) {
	isText := fe.Kind() == reflect.String

	switch fe.Tag() {
	case "required", "email", "len", "gt", "hexcolor":
		return "validation." + fe.Tag(), fe.Param()
	case "min", "max":
		if isText {
			return "validation." + fe.Tag() + "_text", fe.Param()
		}
		return "validation." + fe.Tag(), fe.Param()
	case "oneof":
		return "validation.oneof", strings.ReplaceAll(fe.Param(), " ", ", ")
	case "datetime":
		return "validation.datetime", readableLayout(fe.Param())
	default:
		return "validation.invalid", ""
	}
}

func readableLayout(layout string) string {
	return strings.NewReplacer("2006", "YYYY", "01", "MM", "02", "DD").Replace(layout)
}
