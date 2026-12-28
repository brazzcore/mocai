package mocai

import (
	"errors"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/brazzcore/mocai/pkg/mocai/entities/address"
	"github.com/brazzcore/mocai/pkg/mocai/entities/company"
	companycountries "github.com/brazzcore/mocai/pkg/mocai/entities/company/countries"
	"github.com/brazzcore/mocai/pkg/mocai/entities/person"
	"github.com/brazzcore/mocai/pkg/mocai/translations"
)

func TestNewMockerDefaults(t *testing.T) {
	m := NewMocker()
	if m.Language() != "ptbr" {
		t.Errorf("expected default language 'ptbr', got %q", m.Language())
	}
}

func TestNewMockerWithOptions(t *testing.T) {
	m := NewMocker(
		WithLanguage("en_us"),
		WithFormatted(true),
	)
	if m.Language() != "en_us" {
		t.Errorf("expected language 'en_us', got %q", m.Language())
	}
}

func TestMockerImplementsMockGenerator(t *testing.T) {
	var _ MockGenerator = NewMocker()
}

func TestNewMockerWithRandSource(t *testing.T) {
	rnd := translations.NewSafeRandSource(&fixedRand{val: 5})
	m := NewMocker(WithRandSource(rnd))
	if m == nil {
		t.Fatal("expected non-nil Mocker")
	}
}

func TestNewPerson(t *testing.T) {
	m := NewMocker(WithLanguage("ptbr"))
	p, err := m.NewPerson()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if p.FirstNameMale == "" || p.LastName == "" {
		t.Errorf("person has empty fields: %+v", p)
	}
}

func TestNewAddress(t *testing.T) {
	m := NewMocker(WithLanguage("ptbr"))
	addr, err := m.NewAddress()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if addr.Street == "" || addr.City == "" || addr.State == "" {
		t.Errorf("address has empty fields: %+v", addr)
	}
}

func TestNewCompany(t *testing.T) {
	m := NewMocker(WithLanguage("ptbr"))
	comp, err := m.NewCompany()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if comp.BrazilianCompany.Name == "" || comp.BrazilianCompany.CNPJ == "" {
		t.Errorf("company has empty fields: %+v", comp)
	}
}

func TestNewCPF(t *testing.T) {
	m := NewMocker(WithLanguage("ptbr"))
	cpfVal, err := m.NewCPF()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cpfVal.Number == "" {
		t.Error("CPF number is empty")
	}
}

func TestNewCertificate(t *testing.T) {
	m := NewMocker(WithLanguage("ptbr"))
	cert, err := m.NewCertificate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cert.Brazil == nil {
		t.Error("certificate Brazil is nil")
	}
}

func TestNewNationalID(t *testing.T) {
	m := NewMocker(WithLanguage("ptbr"))
	nid, err := m.NewNationalID()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if nid.BrazilianRG.Number == "" {
		t.Error("RG number is empty")
	}
}

func TestNewVoteRegistration(t *testing.T) {
	m := NewMocker(WithLanguage("ptbr"))
	vr, err := m.NewVoteRegistration()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if vr.BrazilianVoteRegistration.Number == "" {
		t.Error("vote registration number is empty")
	}
}

func TestNewGender(t *testing.T) {
	m := NewMocker(WithLanguage("ptbr"))
	g, err := m.NewGender()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if g.Identity == "" {
		t.Error("gender identity is empty")
	}
}

func TestNewPhone(t *testing.T) {
	m := NewMocker(WithLanguage("ptbr"))
	ph, err := m.NewPhone()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ph.AreaCode == "" || ph.Number == "" {
		t.Errorf("phone has empty fields: %+v", ph)
	}
}

func TestMockerUnsupportedLanguageUniform(t *testing.T) {
	for _, lang := range []string{"xyz", "en_us"} {
		m := NewMocker(WithLanguage(lang))

		checks := []struct {
			name string
			err  error
		}{
			{"NewPerson", func() error { _, err := m.NewPerson(); return err }()},
			{"NewGender", func() error { _, err := m.NewGender(); return err }()},
			{"NewCompany", func() error { _, err := m.NewCompany(); return err }()},
			{"NewVoteRegistration", func() error { _, err := m.NewVoteRegistration(); return err }()},
			{"NewNationalID", func() error { _, err := m.NewNationalID(); return err }()},
			{"NewAddress", func() error { _, err := m.NewAddress(); return err }()},
			{"NewCPF", func() error { _, err := m.NewCPF(); return err }()},
			{"NewCertificate", func() error { _, err := m.NewCertificate(); return err }()},
			{"NewPhone", func() error { _, err := m.NewPhone(); return err }()},
		}

		for _, c := range checks {
			if !errors.Is(c.err, translations.ErrUnsupportedLanguage) {
				t.Errorf("%s(%q): expected ErrUnsupportedLanguage, got %v", c.name, lang, c.err)
			}
		}
	}
}

func TestMockerEmptyLanguageDefaultsToPtbr(t *testing.T) {
	m := NewMocker(WithLanguage(""))

	if _, err := m.NewPerson(); err != nil {
		t.Errorf("NewPerson: unexpected error: %v", err)
	}
	if _, err := m.NewGender(); err != nil {
		t.Errorf("NewGender: unexpected error: %v", err)
	}
	if _, err := m.NewCompany(); err != nil {
		t.Errorf("NewCompany: unexpected error: %v", err)
	}
	if _, err := m.NewVoteRegistration(); err != nil {
		t.Errorf("NewVoteRegistration: unexpected error: %v", err)
	}
	if _, err := m.NewNationalID(); err != nil {
		t.Errorf("NewNationalID: unexpected error: %v", err)
	}
	if _, err := m.NewAddress(); err != nil {
		t.Errorf("NewAddress: unexpected error: %v", err)
	}
	if _, err := m.NewCPF(); err != nil {
		t.Errorf("NewCPF: unexpected error: %v", err)
	}
	if _, err := m.NewCertificate(); err != nil {
		t.Errorf("NewCertificate: unexpected error: %v", err)
	}
	if _, err := m.NewPhone(); err != nil {
		t.Errorf("NewPhone: unexpected error: %v", err)
	}
}

type stubAddressProvider struct {
	gotLang string
	res     *address.Address
	err     error
}

func (s *stubAddressProvider) GenerateAddress(lang string) (*address.Address, error) {
	s.gotLang = lang
	return s.res, s.err
}

type stubPersonProvider struct {
	gotLang      string
	gotFormatted bool
	res          *person.Person
	err          error
}

func (s *stubPersonProvider) GeneratePerson(lang string, formatted bool) (*person.Person, error) {
	s.gotLang = lang
	s.gotFormatted = formatted
	return s.res, s.err
}

type stubCompanyProvider struct {
	gotLang      string
	gotFormatted bool
	res          *company.Company
	err          error
}

func (s *stubCompanyProvider) GenerateCompany(lang string, formatted bool) (*company.Company, error) {
	s.gotLang = lang
	s.gotFormatted = formatted
	return s.res, s.err
}

func TestMockerWithCustomProviders(t *testing.T) {
	expectedAddr := &address.Address{Street: "Rua Teste", Number: 100, City: "São Paulo", State: "São Paulo", UF: "SP", ZIP: "01001000"}
	expectedPerson := &person.Person{FirstNameMale: "João", LastName: "Silva", Age: 30}
	expectedCompany := &company.Company{
		BrazilianCompany: companycountries.BrazilianCompany{Name: "Empresa Teste", CNPJ: "12.345.678/0001-95"},
	}

	addrProv := &stubAddressProvider{res: expectedAddr}
	personProv := &stubPersonProvider{res: expectedPerson}
	companyProv := &stubCompanyProvider{res: expectedCompany}

	m := NewMocker(
		WithLanguage("ptbr"),
		WithFormatted(true),
		WithAddressProvider(addrProv),
		WithPersonProvider(personProv),
		WithCompanyProvider(companyProv),
	)

	gotAddr, err := m.NewAddress()
	if err != nil || gotAddr != expectedAddr || addrProv.gotLang != "ptbr" {
		t.Fatalf("unexpected address provider result: got=%+v err=%v lang=%q", gotAddr, err, addrProv.gotLang)
	}

	gotPerson, err := m.NewPerson()
	if err != nil || gotPerson != expectedPerson || personProv.gotLang != "ptbr" || !personProv.gotFormatted {
		t.Fatalf("unexpected person provider result: got=%+v err=%v lang=%q formatted=%v", gotPerson, err, personProv.gotLang, personProv.gotFormatted)
	}

	gotCompany, err := m.NewCompany()
	if err != nil || gotCompany != expectedCompany || companyProv.gotLang != "ptbr" || !companyProv.gotFormatted {
		t.Fatalf("unexpected company provider result: got=%+v err=%v lang=%q formatted=%v", gotCompany, err, companyProv.gotLang, companyProv.gotFormatted)
	}

	providerErr := errors.New("provider failure")
	mErr := NewMocker(
		WithAddressProvider(&stubAddressProvider{err: providerErr}),
		WithPersonProvider(&stubPersonProvider{err: providerErr}),
		WithCompanyProvider(&stubCompanyProvider{err: providerErr}),
	)

	if _, err := mErr.NewAddress(); !errors.Is(err, providerErr) {
		t.Errorf("expected address provider error, got %v", err)
	}
	if _, err := mErr.NewPerson(); !errors.Is(err, providerErr) {
		t.Errorf("expected person provider error, got %v", err)
	}
	if _, err := mErr.NewCompany(); !errors.Is(err, providerErr) {
		t.Errorf("expected company provider error, got %v", err)
	}
}

func TestMockerWithFormatted(t *testing.T) {
	formattedMocker := NewMocker(WithLanguage("ptbr"), WithFormatted(true))
	plainMocker := NewMocker(WithLanguage("ptbr"), WithFormatted(false))

	cpfFmt, err := formattedMocker.NewCPF()
	if err != nil || len(cpfFmt.Number) != 14 || !strings.Contains(cpfFmt.Number, "-") {
		t.Errorf("expected formatted CPF, got %+v, err=%v", cpfFmt, err)
	}
	cpfPlain, err := plainMocker.NewCPF()
	if err != nil || len(cpfPlain.Number) != 11 {
		t.Errorf("expected unformatted CPF (11 chars), got %+v, err=%v", cpfPlain, err)
	}

	personFmt, err := formattedMocker.NewPerson()
	if err != nil || len(personFmt.CPF.Number) != 14 {
		t.Errorf("expected formatted Person CPF, got %+v, err=%v", personFmt, err)
	}

	compFmt, err := formattedMocker.NewCompany()
	if err != nil || len(compFmt.BrazilianCompany.CNPJ) != 18 || !strings.Contains(compFmt.BrazilianCompany.CNPJ, "/") {
		t.Errorf("expected formatted CNPJ, got %+v, err=%v", compFmt, err)
	}
	compPlain, err := plainMocker.NewCompany()
	if err != nil || len(compPlain.BrazilianCompany.CNPJ) != 14 {
		t.Errorf("expected unformatted CNPJ (14 chars), got %+v, err=%v", compPlain, err)
	}

	rgFmt, err := formattedMocker.NewNationalID()
	if err != nil || len(rgFmt.BrazilianRG.Number) != 12 || !strings.Contains(rgFmt.BrazilianRG.Number, "-") {
		t.Errorf("expected formatted RG, got %+v, err=%v", rgFmt, err)
	}
	rgPlain, err := plainMocker.NewNationalID()
	if err != nil || len(rgPlain.BrazilianRG.Number) != 9 {
		t.Errorf("expected unformatted RG (9 chars), got %+v, err=%v", rgPlain, err)
	}

	vrFmt, err := formattedMocker.NewVoteRegistration()
	if err != nil || len(vrFmt.BrazilianVoteRegistration.Number) != 14 || !strings.Contains(vrFmt.BrazilianVoteRegistration.Number, " ") {
		t.Errorf("expected formatted vote registration, got %+v, err=%v", vrFmt, err)
	}
	vrPlain, err := plainMocker.NewVoteRegistration()
	if err != nil || len(vrPlain.BrazilianVoteRegistration.Number) != 12 {
		t.Errorf("expected unformatted vote registration (12 chars), got %+v, err=%v", vrPlain, err)
	}

	certFmt, err := formattedMocker.NewCertificate()
	if err != nil || !strings.Contains(certFmt.Brazil.BirthCertificate.Number, "-") {
		t.Errorf("expected formatted certificate, got %+v, err=%v", certFmt, err)
	}
	certPlain, err := plainMocker.NewCertificate()
	if err != nil || len(certPlain.Brazil.BirthCertificate.Number) != 32 {
		t.Errorf("expected unformatted certificate (32 chars), got %+v, err=%v", certPlain, err)
	}
}

type randV2Adapter struct {
	r *rand.Rand
}

func (a *randV2Adapter) Intn(n int) int {
	return a.r.IntN(n)
}

func TestMockerDeterministicWithRandSource(t *testing.T) {
	rnd1 := translations.NewSafeRandSource(&randV2Adapter{r: rand.New(rand.NewPCG(42, 99))})
	rnd2 := translations.NewSafeRandSource(&randV2Adapter{r: rand.New(rand.NewPCG(42, 99))})

	m1 := NewMocker(WithLanguage("ptbr"), WithFormatted(true), WithRandSource(rnd1))
	m2 := NewMocker(WithLanguage("ptbr"), WithFormatted(true), WithRandSource(rnd2))

	p1, err1 := m1.NewPerson()
	p2, err2 := m2.NewPerson()
	if err1 != nil || err2 != nil || p1.FirstNameMale != p2.FirstNameMale || p1.LastName != p2.LastName || p1.CPF.Number != p2.CPF.Number || p1.Age != p2.Age {
		t.Errorf("expected deterministic Person, got %+v vs %+v (errs: %v, %v)", p1, p2, err1, err2)
	}

	a1, err1 := m1.NewAddress()
	a2, err2 := m2.NewAddress()
	if err1 != nil || err2 != nil || *a1 != *a2 {
		t.Errorf("expected deterministic Address, got %+v vs %+v (errs: %v, %v)", a1, a2, err1, err2)
	}

	c1, err1 := m1.NewCompany()
	c2, err2 := m2.NewCompany()
	if err1 != nil || err2 != nil || c1.BrazilianCompany != c2.BrazilianCompany {
		t.Errorf("expected deterministic Company, got %+v vs %+v (errs: %v, %v)", c1, c2, err1, err2)
	}

	cpf1, err1 := m1.NewCPF()
	cpf2, err2 := m2.NewCPF()
	if err1 != nil || err2 != nil || cpf1.Number != cpf2.Number {
		t.Errorf("expected deterministic CPF, got %+v vs %+v", cpf1, cpf2)
	}

	rg1, err1 := m1.NewNationalID()
	rg2, err2 := m2.NewNationalID()
	if err1 != nil || err2 != nil || rg1.BrazilianRG != rg2.BrazilianRG {
		t.Errorf("expected deterministic RG, got %+v vs %+v", rg1, rg2)
	}

	vr1, err1 := m1.NewVoteRegistration()
	vr2, err2 := m2.NewVoteRegistration()
	if err1 != nil || err2 != nil || vr1.BrazilianVoteRegistration != vr2.BrazilianVoteRegistration {
		t.Errorf("expected deterministic VoteRegistration, got %+v vs %+v", vr1, vr2)
	}

	g1, err1 := m1.NewGender()
	g2, err2 := m2.NewGender()
	if err1 != nil || err2 != nil || g1.Identity != g2.Identity {
		t.Errorf("expected deterministic Gender, got %+v vs %+v", g1, g2)
	}

	ph1, err1 := m1.NewPhone()
	ph2, err2 := m2.NewPhone()
	if err1 != nil || err2 != nil || *ph1 != *ph2 {
		t.Errorf("expected deterministic Phone, got %+v vs %+v", ph1, ph2)
	}
}

// fixedRand is a test helper that always returns the same value.
type fixedRand struct {
	val int
}

func (f *fixedRand) Intn(n int) int {
	if f.val >= n {
		return 0
	}

	return f.val
}
