package validator

import (
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// ValidateStruct валидирует структуру по тегам
func ValidateStruct(s interface{}) error {
	return validate.Struct(s)
}
