// Package cnpj validates Brazilian CNPJs (numeric and the 2026 alphanumeric format), formats
// them and looks companies up via Minha Receita for Laravel for Go, with a per-process cache.
package cnpj

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ErrInvalid is returned for input whose check digits don't match.
var ErrInvalid = errors.New("cnpj: invalid CNPJ")

// ErrNotFound is returned when the lookup has no company for the CNPJ.
var ErrNotFound = errors.New("cnpj: not found")

// Config holds the package settings.
type Config struct {
	URL      string        // CNPJ_URL, default https://minhareceita.org
	Timeout  time.Duration // CNPJ_TIMEOUT (seconds), default 10
	CacheTTL time.Duration // CNPJ_CACHE_TTL (seconds); 0 = cached for the process lifetime
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{URL: "https://minhareceita.org", Timeout: 10 * time.Second}
}

// Company is a company record.
type Company struct {
	CNPJ              string
	RazaoSocial       string
	NomeFantasia      string
	UF                string
	Municipio         string
	SituacaoCadastral string
	Data              map[string]any // the full Minha Receita payload
}

// Sanitize returns the normalized CNPJ (14 chars, uppercase) when the check digits match.
// It accepts punctuation, short numeric input (left-padded) and alphanumeric bases.
func Sanitize(cnpj string) (string, bool) {
	value := strings.ToUpper(strings.Map(func(r rune) rune {
		if strings.ContainsRune("./- ", r) {
			return -1
		}
		return r
	}, cnpj))
	if value == "" {
		return "", false
	}
	if strings.Trim(value, "0123456789") == "" && len(value) < 14 {
		value = strings.Repeat("0", 14-len(value)) + value
	}
	if len(value) != 14 || strings.Trim(value[:12], "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" ||
		strings.Trim(value[12:], "0123456789") != "" || strings.Count(value, value[:1]) == 14 {
		return "", false
	}
	base := value[:12]
	base += string(rune('0' + checkDigit(base)))
	base += string(rune('0' + checkDigit(base)))
	return value, base == value
}

// IsValid reports whether the check digits match.
func IsValid(cnpj string) bool {
	_, ok := Sanitize(cnpj)
	return ok
}

// Format turns 12345678000195 into 12.345.678/0001-95 (other input is returned as is).
func Format(cnpj string) string {
	if len(cnpj) != 14 {
		return cnpj
	}
	return fmt.Sprintf("%s.%s.%s/%s-%s", cnpj[0:2], cnpj[2:5], cnpj[5:8], cnpj[8:12], cnpj[12:14])
}

// checkDigit is modulo 11 with weights 2..9 from the right; letters count as ASCII - 48.
func checkDigit(value string) int {
	sum, weight := 0, 2
	for i := len(value) - 1; i >= 0; i-- {
		sum += int(value[i]-'0') * weight
		if weight++; weight > 9 {
			weight = 2
		}
	}
	if rest := sum % 11; rest >= 2 {
		return 11 - rest
	}
	return 0
}

type cached struct {
	company Company
	at      time.Time
}

// Lookup is the CNPJ lookup service.
type Lookup struct {
	configure []func(cfg *Config)
	config    Config
	// ponytail: per-process cache instead of the PHP package's cnpj table.
	cache sync.Map
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Lookup {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Lookup{configure: configure, config: cfg}
}

// Register reads CNPJ_*.
func (l *Lookup) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.URL = env.String("CNPJ_URL", cfg.URL)
	cfg.Timeout = time.Duration(env.Int("CNPJ_TIMEOUT", 10)) * time.Second
	cfg.CacheTTL = time.Duration(env.Int("CNPJ_CACHE_TTL", 0)) * time.Second
	for _, c := range l.configure {
		c(&cfg)
	}
	l.config = cfg
	l.cache.Clear()
	app.Services(l)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Lookup { return laravel.ServicesOf[*Lookup](ctx) }

// Find returns the company for a CNPJ in any formatting: ErrInvalid for bad check digits,
// ErrNotFound when Minha Receita has no record, or the transport error.
func (l *Lookup) Find(ctx context.Context, cnpj string) (Company, error) {
	cnpj, ok := Sanitize(cnpj)
	if !ok {
		return Company{}, ErrInvalid
	}
	if hit, ok := l.cache.Load(cnpj); ok {
		if c := hit.(cached); l.config.CacheTTL <= 0 || time.Since(c.at) < l.config.CacheTTL {
			return c.company, nil
		}
	}
	res, err := httpclient.Timeout(l.config.Timeout).AcceptJSON().Get(ctx, strings.TrimRight(l.config.URL, "/")+"/"+cnpj)
	if err != nil {
		return Company{}, err
	}
	var data map[string]any
	_ = json.Unmarshal(res.Body, &data)
	text := func(key string) string { s, _ := data[key].(string); return s }
	if res.Failed() || text("cnpj") == "" {
		return Company{}, ErrNotFound
	}
	company := Company{CNPJ: cnpj, RazaoSocial: text("razao_social"), NomeFantasia: text("nome_fantasia"),
		UF: text("uf"), Municipio: text("municipio"), SituacaoCadastral: text("descricao_situacao_cadastral"), Data: data}
	l.cache.Store(cnpj, cached{company, time.Now()})
	return company, nil
}

// Check reports whether the CNPJ resolves to a company.
func (l *Lookup) Check(ctx context.Context, cnpj string) bool {
	_, err := l.Find(ctx, cnpj)
	return err == nil
}
