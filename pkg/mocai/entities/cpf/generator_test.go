package cpf

import (
	"errors"
	"testing"

	"github.com/brazzcore/mocai/pkg/mocai/translations"
)

func TestGenerateCPF(t *testing.T) {
	cpfVal, err := NewCPF("ptbr", false, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cpfVal.Number) != 11 {
		t.Errorf("expected 11 digits, got %d: %s", len(cpfVal.Number), cpfVal.Number)
	}
}

func TestGenerateCPFFormatted(t *testing.T) {
	cpfVal, err := NewCPF("ptbr", true, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(cpfVal.Number) != 14 {
		t.Errorf("expected 14 chars formatted, got %d: %s", len(cpfVal.Number), cpfVal.Number)
	}
}

func TestGeneratedCPFIsValid(t *testing.T) {
	for i := 0; i < 100; i++ {
		cpfVal, err := NewCPF("ptbr", false, nil)
		if err != nil {
			t.Fatalf("unexpected error on iteration %d: %v", i, err)
		}

		if !ValidateCPF(cpfVal.Number) {
			t.Errorf("generated CPF is invalid: %s", cpfVal.Number)
		}
	}
}

func TestGeneratedCPFFormattedIsValid(t *testing.T) {
	for i := 0; i < 100; i++ {
		cpfVal, err := NewCPF("ptbr", true, nil)
		if err != nil {
			t.Fatalf("unexpected error on iteration %d: %v", i, err)
		}

		if !ValidateCPF(cpfVal.Number) {
			t.Errorf("generated formatted CPF is invalid: %s", cpfVal.Number)
		}
	}
}

func TestCPFDeterministic(t *testing.T) {
	rnd1 := &fixedRand{sequence: []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, idx: 0}
	rnd2 := &fixedRand{sequence: []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, idx: 0}

	cpf1, err := NewCPF("ptbr", false, rnd1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cpf2, err := NewCPF("ptbr", false, rnd2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cpf1.Number != cpf2.Number {
		t.Errorf("expected deterministic output, got %s and %s", cpf1.Number, cpf2.Number)
	}
}

func TestCPFErrorIsSentinel(t *testing.T) {
	err := ErrInvalidCPF
	if !errors.Is(err, ErrInvalidCPF) {
		t.Error("expected ErrInvalidCPF to match with errors.Is")
	}
}

func TestCPFAllSameDigitsPrevented(t *testing.T) {
	for _, digit := range []int{0, 1, 5, 9} {
		for _, formatted := range []bool{false, true} {
			rnd := &fixedRand{sequence: []int{digit}, idx: 0}
			cpfVal, err := NewCPF("ptbr", formatted, rnd)
			if err != nil {
				t.Fatalf("unexpected error for digit %d (formatted=%v): %v", digit, formatted, err)
			}
			if !ValidateCPF(cpfVal.Number) {
				t.Errorf("generated CPF for repeated digit %d (formatted=%v) is invalid: %s", digit, formatted, cpfVal.Number)
			}
		}
	}
}

func TestCPFLanguageValidation(t *testing.T) {
	cpfVal, err := NewCPF("", false, nil)
	if err != nil {
		t.Fatalf("expected empty language to default to ptbr, got error: %v", err)
	}
	if !ValidateCPF(cpfVal.Number) {
		t.Errorf("expected valid CPF, got %q", cpfVal.Number)
	}

	for _, lang := range []string{"xyz", "en_us"} {
		_, err := NewCPF(lang, false, nil)
		if !errors.Is(err, translations.ErrUnsupportedLanguage) {
			t.Errorf("expected ErrUnsupportedLanguage for %q, got %v", lang, err)
		}
	}
}

func TestValidateCPF(t *testing.T) {
	tests := []struct {
		name string
		cpf  string
		want bool
	}{
		{"valid unformatted", "52998224725", true},
		{"valid formatted", "529.982.247-25", true},
		{"all zeros", "00000000000", false},
		{"all ones formatted", "111.111.111-11", false},
		{"too short", "5299822472", false},
		{"too long", "529982247250", false},
		{"non-numeric", "5299822472a", false},
		{"wrong first check digit", "52998224735", false},
		{"wrong second check digit", "52998224726", false},
		{"empty", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ValidateCPF(tc.cpf); got != tc.want {
				t.Errorf("ValidateCPF(%q) = %v, want %v", tc.cpf, got, tc.want)
			}
		})
	}
}

// fixedRand is a test helper that returns values from a sequence.
type fixedRand struct {
	sequence []int
	idx      int
}

func (f *fixedRand) Intn(n int) int {
	if len(f.sequence) == 0 {
		return 0
	}

	val := f.sequence[f.idx%len(f.sequence)]
	f.idx++
	if val >= n {
		return val % n
	}
	return val
}
