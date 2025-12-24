package enums

import (
	"log"
	"reflect"
	"strings"
	"suplier/utils"

	"github.com/go-playground/validator/v10"

	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"

	translations "github.com/go-playground/validator/v10/translations/id"
)

func ValidateRequest(data any) *utils.ErrField {

	lang := id.New()
	uni := ut.New(lang)
	trans, _ := uni.GetTranslator("id")

	validate := validator.New()

	translations.RegisterDefaultTranslations(validate, trans)
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	err := validate.Struct(data)

	if err != nil {

		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			outs := utils.ErrField{}
			for _, e := range validationErrors {
				outs[e.Field()] = e.Translate(trans)
			}
			return &outs
		}
		log.Println("Validation error:", err)
	}
	return nil
}
