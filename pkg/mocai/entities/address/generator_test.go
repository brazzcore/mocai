package address

import (
	"errors"
	"testing"

	"github.com/brazzcore/mocai/pkg/mocai/translations"
)

func TestGenerateAddress(t *testing.T) {
	addr, err := NewAddress("ptbr", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if addr.Street == "" {
		t.Error("Street is empty")
	}

	if addr.City == "" {
		t.Error("City is empty")
	}

	if addr.State == "" {
		t.Error("State is empty")
	}

	if addr.UF == "" {
		t.Error("UF is empty")
	}

	if addr.ZIP == "" {
		t.Error("ZIP is empty")
	}

	if addr.Number <= 0 {
		t.Errorf("Number should be positive, got %d", addr.Number)
	}
}

func TestGenerateAddressEmptyLanguageDefaultsToPtbr(t *testing.T) {
	addr, err := NewAddress("", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if addr.Street == "" || addr.City == "" {
		t.Errorf("address has empty fields with default language: %+v", addr)
	}
}

func TestGenerateAddressUnsupportedLanguage(t *testing.T) {
	for _, lang := range []string{"xyz", "en_us"} {
		_, err := NewAddress(lang, nil)
		if !errors.Is(err, translations.ErrUnsupportedLanguage) {
			t.Errorf("expected ErrUnsupportedLanguage for %q, got %v", lang, err)
		}
	}
}

func TestGenerateMultipleAddresses(t *testing.T) {
	for i := 0; i < 50; i++ {
		addr, err := NewAddress("ptbr", nil)
		if err != nil {
			t.Fatalf("unexpected error on iteration %d: %v", i, err)
		}

		if addr.Street == "" || addr.City == "" || addr.State == "" {
			t.Errorf("address has empty fields on iteration %d: %+v", i, addr)
		}
	}
}

type fixedZeroRand struct{}

func (fixedZeroRand) Intn(int) int {
	return 0
}

func TestGenerateAddressPositiveNumberWithZeroRand(t *testing.T) {
	addr, err := NewAddress("ptbr", fixedZeroRand{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr.Number != 1 {
		t.Errorf("expected Number 1 when rand returns 0, got %d", addr.Number)
	}
}
