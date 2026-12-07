![Laravel Go CNPJ](banners/laravel-go-cnpj.png)

# Laravel Go CNPJ

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-cnpj?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-cnpj/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-cnpj/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-cnpj/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-cnpj?style=flat-square)](LICENSE.md)

Brazilian CNPJ for [Laravel for Go](https://go.laravel.com):

- validation of numeric CNPJs and the 2026 alphanumeric format (check digits, any punctuation);
- formatting (`11.222.333/0001-81`);
- company lookup via [Minha Receita](https://minhareceita.org), cached per process.

Go port of [jeffersongoncalves/laravel-cnpj](https://github.com/jeffersongoncalves/laravel-cnpj). The PHP package caches in a `cnpj` table and returns an empty result on failure; this one caches in memory and returns `ErrInvalid` / `ErrNotFound` / the transport error.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-cnpj
```

```go
import "github.com/jeffersongoncalves/laravel-go-cnpj"

laravel.Options{
	Packages: []laravel.Package{cnpj.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `CNPJ_URL` | `https://minhareceita.org` | Lookup API (self-hosted Minha Receita works too) |
| `CNPJ_TIMEOUT` | `10` | Seconds |
| `CNPJ_CACHE_TTL` | `0` | Seconds; `0` = cached for the process lifetime |

## Usage

```go
cnpj.IsValid("12.ABC.345/01DE-35")         // true
value, ok := cnpj.Sanitize("11.222.333/0001-81") // "11222333000181", true
cnpj.Format("11222333000181")              // "11.222.333/0001-81"

company, err := cnpj.From(r).Find(r, "11.222.333/0001-81")
company.RazaoSocial       // "ACME LTDA"
company.SituacaoCadastral // "ATIVA"
company.Data              // the full Minha Receita payload

ok := cnpj.From(r).Check(r, "11222333000181")
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
