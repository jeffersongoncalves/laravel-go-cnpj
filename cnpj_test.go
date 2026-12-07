package cnpj_test

import (
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-cnpj"
)

func TestValidatesNumericAndAlphanumeric(t *testing.T) {
	if got, ok := cnpj.Sanitize("11.222.333/0001-81"); !ok || got != "11222333000181" {
		t.Errorf("Sanitize = %q, %v", got, ok)
	}
	for in, want := range map[string]bool{
		"11222333000181":     true,
		"11222333000182":     false, // wrong check digit
		"11111111111111":     false, // repeated digits
		"abc":                false,
		"12.ABC.345/01DE-35": true, // Receita Federal's alphanumeric example
	} {
		if got := cnpj.IsValid(in); got != want {
			t.Errorf("IsValid(%q) = %v", in, got)
		}
	}
	if got := cnpj.Format("11222333000181"); got != "11.222.333/0001-81" {
		t.Errorf("Format = %q", got)
	}
}

func TestLooksUpAndCaches(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{cnpj.New()}})
	fake := httpclienttest.New(client).Respond("https://minhareceita.org/11222333000181", httpclienttest.JSON(map[string]any{
		"cnpj": "11222333000181", "razao_social": "ACME LTDA", "nome_fantasia": "Acme", "uf": "SP",
		"municipio": "SAO PAULO", "descricao_situacao_cadastral": "ATIVA",
	}))
	ctx := client.Context()
	lookup := cnpj.From(ctx)

	company, err := lookup.Find(ctx, "11.222.333/0001-81")
	if err != nil || company.RazaoSocial != "ACME LTDA" || company.SituacaoCadastral != "ATIVA" || company.Data["uf"] != "SP" {
		t.Errorf("Find = %+v, %v", company, err)
	}
	if !lookup.Check(ctx, "11222333000181") {
		t.Error("cached CNPJ should check")
	}
	if _, err := lookup.Find(ctx, "11222333000182"); !errors.Is(err, cnpj.ErrInvalid) {
		t.Errorf("invalid = %v", err)
	}
	fake.AssertSentCount(1)
}
