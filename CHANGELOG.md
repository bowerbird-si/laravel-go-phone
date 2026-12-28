# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.4.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.3

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-phone v0.3.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-phone@v0.4.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-phone v0.4.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.3.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-phone v0.2.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-phone@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-phone v0.3.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-11

Requires go.laravel.com v0.3.0 (was v0.2.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.3.0 (was v0.2.0).

### Migration from 0.1

Before, in `go.mod`:

```text
require (
    github.com/bowerbird-si/laravel-go-phone v0.1.0
    go.laravel.com v0.2.0
)
```

Upgrade both modules together:

```sh
go get github.com/bowerbird-si/laravel-go-phone@v0.2.0 go.laravel.com@v0.3.0
go mod tidy
```

After, in `go.mod`:

```text
require (
    github.com/bowerbird-si/laravel-go-phone v0.2.0
    go.laravel.com v0.3.0
)
```

No changes to calls to this package are needed.

## [0.1.0] - 2026-12-04

### Added

- Parse, validate and format phone numbers with libphonenumber v9.0.44 metadata.
- Validate Laravel form fields with country and type rules.
- Store canonical E.164 or original text in Laravel models.
- Migration guide from propaganistas/laravel-phone 6.1.0 and shared PHP conformance tests.
