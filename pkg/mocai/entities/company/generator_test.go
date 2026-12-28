package company

import (
	"errors"
	"testing"

	"github.com/brazzcore/mocai/pkg/mocai/entities/cnpj"
	"github.com/brazzcore/mocai/pkg/mocai/translations"
)

func TestNewCompany(t *testing.T) {
	comp, err := NewCompany("ptbr", false, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if comp.BrazilianCompany.Name == "" {
		t.Error("expected non-empty company name")
	}
	if !cnpj.ValidateCNPJ(comp.BrazilianCompany.CNPJ) {
		t.Errorf("expected valid CNPJ, got %q", comp.BrazilianCompany.CNPJ)
	}
}

func TestNewCompanyFormatted(t *testing.T) {
	comp, err := NewCompany("", true, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(comp.BrazilianCompany.CNPJ) != 18 {
		t.Errorf("expected 18 char formatted CNPJ, got %d (%q)", len(comp.BrazilianCompany.CNPJ), comp.BrazilianCompany.CNPJ)
	}
}

func TestNewCompanyUnsupportedLang(t *testing.T) {
	_, err := NewCompany("xyz", false, nil)
	if !errors.Is(err, translations.ErrUnsupportedLanguage) {
		t.Errorf("expected ErrUnsupportedLanguage, got %v", err)
	}
}
