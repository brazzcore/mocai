package countries

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/brazzcore/mocai/pkg/mocai/translations"
)

// Sentinel errors for vote registration generation.
var (
	ErrInvalidVoteRegistration = errors.New("voteregistration: invalid vote registration")
	ErrInvalidCheckDigit1      = errors.New("voteregistration: invalid check digit 1")
	ErrInvalidCheckDigit2      = errors.New("voteregistration: invalid check digit 2")
)

// BrazilianVoteRegistration represents a Brazilian vote registration.
type BrazilianVoteRegistration struct {
	Section string
	Zone    string
	Number  string
}

// NewBrazilianVoteRegistration generates a new Brazilian vote registration with localized errors.
func NewBrazilianVoteRegistration(isFormatted bool) (*BrazilianVoteRegistration, error) {
	return NewBrazilianVoteRegistrationCustom("ptbr", isFormatted, nil)
}

// calculateCheckDigit1 calculates the first check digit.
// It depends on the sequence number and applies the SP (01) / MG (02) rule.
func calculateCheckDigit1(sequenceNumber string, stateCodeInt int) (string, error) {
	sum := 0
	weights := []int{2, 3, 4, 5, 6, 7, 8, 9}
	for i := 0; i < len(sequenceNumber); i++ {
		digit, err := strconv.Atoi(string(sequenceNumber[i]))
		if err != nil {
			return "", ErrInvalidCheckDigit1
		}
		sum += digit * weights[i]
	}

	checkDigit1 := normalizeVoteCheckDigit(sum%11, stateCodeInt)
	return strconv.Itoa(checkDigit1), nil
}

// calculateCheckDigit2 calculates the second check digit.
// It depends on the state code and the first check digit.
func calculateCheckDigit2(stateCode, checkDigit1 string, stateCodeInt int) (string, error) {
	sum := 0
	weights := []int{7, 8}
	for i := 0; i < len(stateCode); i++ {
		digit, err := strconv.Atoi(string(stateCode[i]))
		if err != nil {
			return "", ErrInvalidCheckDigit2
		}
		sum += digit * weights[i]
	}
	checkDigit1Int, err := strconv.Atoi(checkDigit1)
	if err != nil {
		return "", ErrInvalidCheckDigit2
	}
	sum += checkDigit1Int * 9

	checkDigit2 := normalizeVoteCheckDigit(sum%11, stateCodeInt)
	return strconv.Itoa(checkDigit2), nil
}

func normalizeVoteCheckDigit(remainder, stateCodeInt int) int {
	if remainder == 10 {
		return 0
	}
	// Special case for states 01 (SP) and 02 (MG): remainder 0 becomes 1.
	if (stateCodeInt == 1 || stateCodeInt == 2) && remainder == 0 {
		return 1
	}
	return remainder
}

// NewBrazilianVoteRegistrationCustom generates a Brazilian vote registration with custom language, formatting, and random source.
func NewBrazilianVoteRegistrationCustom(lang string, isFormatted bool, rnd translations.RandSource) (*BrazilianVoteRegistration, error) {
	if lang == "" {
		lang = "en_us"
	}

	supported := false
	if translations.Get(lang, "invalid_vote_registration") != "invalid_vote_registration" {
		supported = true
	}
	if !supported {
		lang = "en_us"
	}

	if rnd == nil {
		rnd = translations.DefaultRandSource()
	}

	// generate a random 3-digit section and zone (001-999)
	section := fmt.Sprintf("%03d", rnd.Intn(999)+1)
	zone := fmt.Sprintf("%03d", rnd.Intn(999)+1)

	// generate an 8-digit sequence number
	sequenceNumber := rnd.Intn(99999999) + 1
	sequenceNumberStr := fmt.Sprintf("%08d", sequenceNumber)

	// generate a random state code 01 to 28
	stateCode := rnd.Intn(28) + 1
	stateCodeStr := fmt.Sprintf("%02d", stateCode)

	// calculate the first check digit
	checkDigit1, err := calculateCheckDigit1(sequenceNumberStr, stateCode)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidCheckDigit1, translations.Get(lang, "invalid_check_digit_1"))
	}

	// calculate the second check digit
	checkDigit2, err := calculateCheckDigit2(stateCodeStr, checkDigit1, stateCode)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidCheckDigit2, translations.Get(lang, "invalid_check_digit_2"))
	}

	// combine everything to form the complete number
	number := sequenceNumberStr + stateCodeStr + checkDigit1 + checkDigit2
	if number == "" || len(number) != 12 {
		return nil, fmt.Errorf("%w: %s", ErrInvalidVoteRegistration, translations.Get(lang, "invalid_vote_registration"))
	}

	if isFormatted {
		number = fmt.Sprintf("%s %s %s", number[:4], number[4:8], number[8:])
	}

	return &BrazilianVoteRegistration{
		Section: section,
		Zone:    zone,
		Number:  number,
	}, nil
}
