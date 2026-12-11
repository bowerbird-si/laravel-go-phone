# Getting started

Install `laravel-go-phone`, normalize a national phone number into E.164, validate a Laravel for Go form field and store canonical or raw text on a model.

The module needs Go 1.27 and `go.laravel.com` v0.3.0.

```sh
go get github.com/bowerbird-si/laravel-go-phone@v0.2.0
```

| Import path | Package alias | Purpose |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-phone` | `phone` | Parse, classify, compare and format numbers (no framework dependency) |
| `github.com/bowerbird-si/laravel-go-phone/validation` | `phonevalidation` | Typed validation rule for Laravel for Go forms |
| `github.com/bowerbird-si/laravel-go-phone/model` | `phonemodel` | SQL (`Scanner`/`Valuer`) and JSON model fields for E.164 and raw text |

## Parse and format your first number

Pass one or more ISO 3166-1 alpha-2 country hints when parsing national input. Numbers that already include an international calling code (such as `+32 470 12 34 56`) parse independently ahead of your hints:

```go
package phone_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-phone"
)

func Example() {
	number, err := phone.Parse("0470 12 34 56", "BE")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(number)
	// Output: +32470123456
}
```

Use `phone.New(raw, countries...)` when you want to retain the original text even if parsing fails (`number.String()` falls back to `number.Raw()`). Use `phone.Parse(raw, countries...)` when you want a parse error immediately.

Parsing and numbering-plan validation are separate checks: a parseable international number can still return `false` from `number.Valid()`. Call `number.Valid()` (or validate with `phonevalidation.Rule()`) before accepting user input.

## Validate a Laravel for Go form field

Attach `phonevalidation.Rule()` with `rule.Field`. By default it reads a sibling `phone_country` field on the same struct before falling back to configured hints:

```go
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
```

## Store numbers on a model

Use `phonemodel.E164` for normalized lookups and `*phonemodel.Raw` when you need to preserve spaces, punctuation or leading zeros alongside a country column:

```go
type Contact struct {
	ID      int64           `json:"id"`
	Phone   phonemodel.E164 `json:"phone"`
	Raw     *phonemodel.Raw `json:"raw"`
	Country string          `json:"country"`
}

canonical, err := phonemodel.NewE164(form.Phone, form.Country)
if err != nil {
	return err
}
raw := phonemodel.Raw(form.Phone)
contact := Contact{Phone: canonical, Raw: &raw, Country: form.Country}
```

## Next steps

- Learn all formatting, classification, equality and marshaling rules in [Parsing and formatting](parsing-and-formatting.md).
- Configure country fields, nested forms, allowlists/blocklists and SQL/JSON model storage in [Validation and models](validation-and-models.md).
- Copy tested examples from the [Cookbook](cookbook.md).
- Look up sentinel errors and edge cases in [Troubleshooting](troubleshooting.md).
