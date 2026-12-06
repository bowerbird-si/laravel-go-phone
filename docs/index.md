# Laravel Go Phone

Parse, validate, format, and store phone numbers in Go and Laravel for Go with E.164 normalization.

Port of [propaganistas/laravel-phone](https://github.com/Propaganistas/Laravel-Phone) 6.1.0 across 166 PHP-generated fixtures. Import the root `phone` package for framework-free parsing and formatting, `/validation` (`phonevalidation`) for Laravel form validation rules, and `/model` (`phonemodel`) for SQL and JSON model fields.

## Start

| If you want to… | Read |
| --- | --- |
| Install the module, parse your first number and validate a form field | [Getting started](getting-started.md) |

## Guides

| If you want to… | Read |
| --- | --- |
| Parse national and international numbers, inspect types, format for dialing and marshal text/JSON | [Parsing and formatting](parsing-and-formatting.md) |
| Configure `phonevalidation.Rule` for forms and store `phonemodel.E164` or `phonemodel.Raw` columns | [Validation and models](validation-and-models.md) |

## Cookbook

| If you want to… | Read |
| --- | --- |
| Copy tested Go recipes for multi-country forms, nested contacts, dialing abroad and model storage | [Cookbook](cookbook.md) |

## Reference

| If you want to… | Read |
| --- | --- |
| Look up sentinel errors, SQL/JSON edge cases and common fixes | [Troubleshooting](troubleshooting.md) |

## Migrating

| If you want to… | Read |
| --- | --- |
| Map PHP Laravel Phone helpers, validation rules and Eloquent casts to Go | [Migrating from PHP](migrating-from-php.md) |

Community package, not affiliated with Laravel.
