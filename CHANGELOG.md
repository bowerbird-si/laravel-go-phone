# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

### Changed

- **Breaking:** requires `go.laravel.com` v0.3.0 (was v0.2.0).

## [0.1.0] - 2026-12-04

### Added

- Parse, validate and format phone numbers with libphonenumber v9.0.44 metadata.
- Validate Laravel form fields with country and type rules.
- Store canonical E.164 or original text in Laravel models.
- Migration guide from propaganistas/laravel-phone 6.1.0 and shared PHP conformance tests.
