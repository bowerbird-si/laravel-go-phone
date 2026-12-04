package phonevalidation_test

import (
	"context"
	"fmt"

	phonevalidation "github.com/bowerbird-si/laravel-go-phone/validation"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func Example() {
	form := struct {
		Phone   string `json:"phone"`
		Country string `json:"phone_country"`
	}{Phone: "0470 12 34 56", Country: "BE"}

	errs, err := validation.Validate(context.Background(), &form,
		rule.Field(&form.Phone, rule.Required, phonevalidation.Rule().Mobile()),
	)
	fmt.Println(len(errs), err)
	// Output: 0 <nil>
}
