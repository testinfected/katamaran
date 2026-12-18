package mint_test

import (
	"testing"

	. "github.com/onsi/gomega"

	. "github.com/testinfected/kogg/internal/mint"
)

// coin is what the tests mint.
type coin struct {
	metal string
	value int
	year  int
	// mark is the mint mark, which only some coins have.
	mark *string
}

// The attributes of a coin.
var (
	metal = NewAttribute[coin, string]()
	value = NewAttribute[coin, int]()
	year  = NewAttribute[coin, int]()
	mark  = NewAttribute[coin, string]()
)

// aCoin mints copper coins of value 1 from 2000, without a mint mark,
// unless told otherwise.
var aCoin = A(func(f *Facts[coin]) coin {
	c := coin{metal: f.Get(metal, "copper"), value: f.Get(value, 1), year: f.Get(year, 2000)}
	if f.Has(mark) {
		c.mark = new(f.Get(mark, ""))
	}
	return c
})

func TestMintsWhatTheRecipeMakesByDefault(t *testing.T) {
	g := NewWithT(t)

	c := Mint(aCoin)

	g.Expect(c).To(Equal(coin{metal: "copper", value: 1, year: 2000}))
}

func TestMintsWithTheFactsGivenInsteadOfTheDefaults(t *testing.T) {
	g := NewWithT(t)

	c := Mint(aCoin.With(metal, "silver"))

	g.Expect(c).To(Equal(coin{metal: "silver", value: 1, year: 2000}))
}

func TestOrdersBranchedFromTheSameOrderAreIndependent(t *testing.T) {
	g := NewWithT(t)
	// Three facts leave the order room to grow, where branches could clash.
	commemorative := aCoin.With(metal, "silver").With(value, 5).With(year, 2026)

	gold := commemorative.With(metal, "gold")
	platinum := commemorative.With(metal, "platinum")

	g.Expect(Mint(gold).metal).To(Equal("gold"))
	g.Expect(Mint(platinum).metal).To(Equal("platinum"))
}

func TestRecipeTellsAFactNotGivenFromAZeroValue(t *testing.T) {
	g := NewWithT(t)

	unmarked := Mint(aCoin)
	blankMark := Mint(aCoin.With(mark, ""))

	g.Expect(unmarked.mark).To(BeNil())
	g.Expect(blankMark.mark).To(HaveValue(BeEmpty()))
}
