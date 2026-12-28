package countries

import (
	"errors"
	"testing"

	"github.com/brazzcore/mocai/pkg/mocai/translations"
)

func TestGenerateVoteRegistration(t *testing.T) {
	vr, err := NewBrazilianVoteRegistrationCustom("ptbr", false, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if vr.Number == "" {
		t.Error("vote registration number is empty")
	}

	if len(vr.Number) != 12 {
		t.Errorf("expected 12 digit number, got %d: %s", len(vr.Number), vr.Number)
	}

	if vr.Section == "" {
		t.Error("section is empty")
	}

	if vr.Zone == "" {
		t.Error("zone is empty")
	}
}

func TestGenerateVoteRegistrationFormatted(t *testing.T) {
	vr, err := NewBrazilianVoteRegistrationCustom("ptbr", true, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(vr.Number) != 14 {
		t.Errorf("expected 14 char formatted number, got %d: %s", len(vr.Number), vr.Number)
	}
}

func TestGenerateVoteRegistrationDefault(t *testing.T) {
	vr, err := NewBrazilianVoteRegistration(false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if vr.Number == "" {
		t.Error("vote registration number is empty")
	}
}

func TestVoteRegistrationErrorIsSentinel(t *testing.T) {
	if !errors.Is(ErrInvalidVoteRegistration, ErrInvalidVoteRegistration) {
		t.Error("expected ErrInvalidVoteRegistration to match with errors.Is")
	}

	if !errors.Is(ErrInvalidCheckDigit1, ErrInvalidCheckDigit1) {
		t.Error("expected ErrInvalidCheckDigit1 to match with errors.Is")
	}

	if !errors.Is(ErrInvalidCheckDigit2, ErrInvalidCheckDigit2) {
		t.Error("expected ErrInvalidCheckDigit2 to match with errors.Is")
	}
}

func TestGenerateMultipleVoteRegistrations(t *testing.T) {
	for i := 0; i < 50; i++ {
		vr, err := NewBrazilianVoteRegistrationCustom("ptbr", false, nil)
		if err != nil {
			t.Fatalf("unexpected error on iteration %d: %v", i, err)
		}

		if vr.Number == "" || len(vr.Number) != 12 {
			t.Errorf("invalid vote registration on iteration %d: %+v", i, vr)
		}
		if vr.Section == "000" || vr.Zone == "000" {
			t.Errorf("expected non-zero section and zone on iteration %d, got section=%q zone=%q", i, vr.Section, vr.Zone)
		}
	}
}

type fixedZeroRand struct{}

func (fixedZeroRand) Intn(int) int {
	return 0
}

func TestVoteRegistrationSectionAndZoneNonZero(t *testing.T) {
	vr, err := NewBrazilianVoteRegistrationCustom("ptbr", false, fixedZeroRand{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vr.Section != "001" {
		t.Errorf("expected Section '001' when rand returns 0, got %q", vr.Section)
	}
	if vr.Zone != "001" {
		t.Errorf("expected Zone '001' when rand returns 0, got %q", vr.Zone)
	}
}

func TestVoteRegistrationCheckDigitErrors(t *testing.T) {
	if _, err := calculateCheckDigit1("1234567a", 1); !errors.Is(err, ErrInvalidCheckDigit1) {
		t.Errorf("expected ErrInvalidCheckDigit1, got %v", err)
	}
	if _, err := calculateCheckDigit2("1a", "0", 1); !errors.Is(err, ErrInvalidCheckDigit2) {
		t.Errorf("expected ErrInvalidCheckDigit2, got %v", err)
	}
	if _, err := calculateCheckDigit2("01", "x", 1); !errors.Is(err, ErrInvalidCheckDigit2) {
		t.Errorf("expected ErrInvalidCheckDigit2, got %v", err)
	}
}

func TestVoteRegistrationSPMGCheckDigits(t *testing.T) {
	// Sequence "00000210" -> 2*7 + 1*8 = 22 (sum % 11 == 0)
	dv1SP, err := calculateCheckDigit1("00000210", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dv1SP != "1" {
		t.Errorf("expected DV1 '1' for SP when remainder is 0, got %q", dv1SP)
	}

	dv1MG, err := calculateCheckDigit1("00000210", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dv1MG != "1" {
		t.Errorf("expected DV1 '1' for MG when remainder is 0, got %q", dv1MG)
	}

	dv1SC, err := calculateCheckDigit1("00000210", 9)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dv1SC != "0" {
		t.Errorf("expected DV1 '0' for SC when remainder is 0, got %q", dv1SC)
	}

	// MG ("02") with dv1="3" -> 0*7 + 2*8 + 3*9 = 43 (43 % 11 == 10 -> must be "0", not "1")
	dv2MG10, err := calculateCheckDigit2("02", "3", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dv2MG10 != "0" {
		t.Errorf("expected DV2 '0' for MG when remainder is 10, got %q", dv2MG10)
	}

	// MG ("02") with dv1="8" -> 0*7 + 2*8 + 8*9 = 88 (88 % 11 == 0 -> must be "1")
	dv2MG0, err := calculateCheckDigit2("02", "8", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dv2MG0 != "1" {
		t.Errorf("expected DV2 '1' for MG when remainder is 0, got %q", dv2MG0)
	}

	// SP ("01") with dv1="4" -> 0*7 + 1*8 + 4*9 = 44 (44 % 11 == 0 -> must be "1")
	dv2SP0, err := calculateCheckDigit2("01", "4", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dv2SP0 != "1" {
		t.Errorf("expected DV2 '1' for SP when remainder is 0, got %q", dv2SP0)
	}
}

func TestVoteRegistrationLanguageValidation(t *testing.T) {
	vr, err := NewBrazilianVoteRegistrationCustom("", false, nil)
	if err != nil {
		t.Fatalf("expected empty language to default to ptbr, got error: %v", err)
	}
	if len(vr.Number) != 12 {
		t.Errorf("expected 12 digits, got %q", vr.Number)
	}

	for _, lang := range []string{"xyz", "en_us"} {
		_, err := NewBrazilianVoteRegistrationCustom(lang, false, nil)
		if !errors.Is(err, translations.ErrUnsupportedLanguage) {
			t.Errorf("expected ErrUnsupportedLanguage for %q, got %v", lang, err)
		}
	}
}
