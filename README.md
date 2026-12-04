# laravel-go-phone

<!-- kit:badges -->
[![CI](https://github.com/bowerbird-si/laravel-go-phone/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/bowerbird-si/laravel-go-phone/actions/workflows/ci.yml)
[![Go 1.27](https://img.shields.io/badge/Go-1.27-blue)](#compatibility)
[![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue)](LICENSE)
<!-- /kit:badges -->

Phone number parsing, validation, formatting and model storage for Laravel for Go.

A port of [propaganistas/laravel-phone](https://github.com/Propaganistas/Laravel-Phone) to Laravel for Go. It aims to produce the same
output as the PHP package, and is tested against fixtures that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-phone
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

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [propaganistas/laravel-phone](https://github.com/Propaganistas/Laravel-Phone) 6.1.0 (commit `7433d79ea4b1`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| partial | 51 | 0 | 0 | 51 | 90 | 2026-12-04 |

Every ability is listed in [`parity.toml`](parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

None yet. Every deliberate difference is listed here, with its reason.

## Installation and configuration

See the [guide](docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Go |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-phone` | none | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
6 tests · 90 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [propaganistas/laravel-phone](https://github.com/Propaganistas/Laravel-Phone). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active. MIT licensed, see [LICENSE](LICENSE).

Community package, not affiliated with Laravel.
