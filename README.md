# laravel-go-phone

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-phone/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-phone/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-phone) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-phone/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20166%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of `propaganistas/laravel-phone` for parsing, validation, formatting and model storage.

Uses libphonenumber to check numbering-plan rules, format numbers for display and store phone numbers as E.164 or original text. The Go port follows [propaganistas/laravel-phone](https://github.com/Propaganistas/Laravel-Phone).

**Status:** alpha.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-phone@v0.4.0
```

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

Use the Laravel rule to validate a mobile number with a sibling country field.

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

CI runs both examples. See [getting started](docs/getting-started.md) for model storage and country hints.

## PHP parity

<!-- kit:parity -->
Follows [propaganistas/laravel-phone](https://github.com/Propaganistas/Laravel-Phone) 6.1.0 (commit `7433d79ea4b1`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 51 | 30 | 21 | 0 | 166 | 2026-12-04 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-phone/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- The parser accepts additional Unicode decimal digits, such as Devanagari. Its 250-byte input limit can reject long, multibyte-padded text accepted by PHP. These rules also apply when detecting a region, validating, or formatting.

- `WithLeniency` returns a new value. The original keeps its country hints and mode.
- The parsed libphonenumber object is private. Parse the `RFC3966` output with libphonenumber if you need that object, including its extension.
- JSON always represents E.164 as a string, including the leading plus sign. PHP's `JSON_NUMERIC_CHECK` flag can turn it into a number.
- Go text encoding stores the E.164 string. Decode that text or JSON to restore a number.
- Add application behavior with ordinary functions. Go method sets are fixed at compile time.
- Use `New` to construct a value and `FormatNumber` to format raw text in one call.

### Validation

- Attach a typed rule directly with `rule.Field`. Use the builder for countries and number types, and `DefaultCountries` for defaults on an individual rule.
- The rule requires string values. Laravel skips null for a non-implicit rule, and a non-string dependent country produces a normal field failure. [Laravel Phone issue #284](https://github.com/Propaganistas/Laravel-Phone/issues/284)
- Use `rule.Message` for a localized message. The application supplies the translation.
- `RootCountryField` reads an explicit path from request data. Use `CountryField` for paths relative to a nested form. [Laravel for Go issue #429](https://github.com/laravel/go-framework/issues/429)

### Model storage

- Pass country hints and values from sibling columns explicitly. A raw field resolves its number after the row is read.
- E.164 model writes require a detectable region. This prevents a write that would fail on a subsequent read.
- The stored text `"0"` is malformed for E.164 and fails raw number conversion. A raw field can still store and serialize that text.
- A nil raw field writes SQL NULL and serializes as JSON null. Empty raw text stays a string in storage and JSON.

## Installation and configuration

Install the module with `go get github.com/bowerbird-si/laravel-go-phone@v0.4.0`. The [guide](docs/index.md) shows rule options and model field types.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-phone` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
22 tests · 166 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-phone`](https://github.com/bowerbird-si/laravel-rust-phone) ([docs](https://oss.bowerbird.si/phone/)): the Rust version of this package.
- [`laravel-go-countries`](https://github.com/bowerbird-si/laravel-go-countries): ISO country codes, calling codes and flags for phone selectors.
- [`laravel-go-disposable-domains`](https://github.com/bowerbird-si/laravel-go-disposable-domains): block disposable email domains alongside phone checks on signup.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [propaganistas/laravel-phone](https://github.com/Propaganistas/Laravel-Phone). Its licence notice is in [NOTICE](NOTICE). Number parsing and metadata come from [nyaruka/phonenumbers](https://github.com/nyaruka/phonenumbers).

## Status and licence

Maintenance status: active. MIT licensed, see [LICENSE](LICENSE).

Community package, not affiliated with Laravel.
