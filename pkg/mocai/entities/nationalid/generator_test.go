package nationalid

import (
	"errors"
	"strings"
	"testing"

	"github.com/brazzcore/mocai/pkg/mocai/translations"
)

func TestNewNationalID(t *testing.T) {
	nid, err := NewNationalID("ptbr", false, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nid.BrazilianRG.Number) != 9 {
		t.Errorf("expected 9 char RG number, got %d (%q)", len(nid.BrazilianRG.Number), nid.BrazilianRG.Number)
	}
}

func TestNewNationalIDFormatted(t *testing.T) {
	nid, err := NewNationalID("", true, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nid.BrazilianRG.Number) != 12 || !strings.Contains(nid.BrazilianRG.Number, "-") {
		t.Errorf("expected formatted RG, got %q", nid.BrazilianRG.Number)
	}
}

func TestNewNationalIDUnsupportedLang(t *testing.T) {
	_, err := NewNationalID("xyz", false, nil)
	if !errors.Is(err, translations.ErrUnsupportedLanguage) {
		t.Errorf("expected ErrUnsupportedLanguage, got %v", err)
	}
}
