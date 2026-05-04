package errors

import (
	"errors"
	"strings"

	"github.com/AbdulrahmanMasoud/go-blog/internal/providers/validation"
	"github.com/go-playground/validator/v10"
)

var errorList = make(map[string]string)

func Init() {
	errorList = map[string]string{}
}

func SetFormErrors(err error) {
	var validationErrors validator.ValidationErrors

	if errors.As(err, &validationErrors) {
		for _, filedError := range validationErrors {
			Add(filedError.Field(), GetErrorMsg(filedError.Tag()))
		}
	}
}

func Add(key string, value string) {
	errorList[strings.ToLower(key)] = value
}

func GetErrorMsg(tag string) string {
	return validation.ErrorMessages()[tag]
}

func Get() map[string]string {
	return errorList
}
