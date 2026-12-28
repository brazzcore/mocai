package certificate

import (
	"errors"
	"strings"
	"testing"

	"github.com/brazzcore/mocai/pkg/mocai/translations"
)

func TestNewCertificate(t *testing.T) {
	cert, err := NewCertificate("ptbr", false, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cert.Brazil == nil || cert.Brazil.BirthCertificate == nil {
		t.Fatalf("expected non-nil Brazil certificates, got %+v", cert)
	}
	if len(cert.Brazil.BirthCertificate.Number) != 32 {
		t.Errorf("expected 32 chars, got %d", len(cert.Brazil.BirthCertificate.Number))
	}
}

func TestNewCertificateFormatted(t *testing.T) {
	cert, err := NewCertificate("", true, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(cert.Brazil.BirthCertificate.Number, "-") {
		t.Errorf("expected formatted certificate with '-', got %q", cert.Brazil.BirthCertificate.Number)
	}
}

func TestNewCertificateUnsupportedLang(t *testing.T) {
	_, err := NewCertificate("xyz", false, nil)
	if !errors.Is(err, translations.ErrUnsupportedLanguage) {
		t.Errorf("expected ErrUnsupportedLanguage, got %v", err)
	}
}
