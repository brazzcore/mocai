package voteregistration

import (
	"errors"
	"strings"
	"testing"

	"github.com/brazzcore/mocai/pkg/mocai/translations"
)

func TestNewVoteRegistration(t *testing.T) {
	vr, err := NewVoteRegistration("ptbr", false, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vr.BrazilianVoteRegistration.Number) != 12 {
		t.Errorf("expected 12 char vote registration, got %d (%q)", len(vr.BrazilianVoteRegistration.Number), vr.BrazilianVoteRegistration.Number)
	}
}

func TestNewVoteRegistrationFormatted(t *testing.T) {
	vr, err := NewVoteRegistration("", true, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vr.BrazilianVoteRegistration.Number) != 14 || !strings.Contains(vr.BrazilianVoteRegistration.Number, " ") {
		t.Errorf("expected formatted vote registration, got %q", vr.BrazilianVoteRegistration.Number)
	}
}

func TestNewVoteRegistrationUnsupportedLang(t *testing.T) {
	_, err := NewVoteRegistration("xyz", false, nil)
	if !errors.Is(err, translations.ErrUnsupportedLanguage) {
		t.Errorf("expected ErrUnsupportedLanguage, got %v", err)
	}
}
