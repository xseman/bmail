package bmail

import (
	"strings"
	"testing"
)

// TestMbankLosesNoEvent covers a table with a row that the parser does not
// know: the other rows must not come back as if they were all of it.
func TestMbankLosesNoEvent(t *testing.T) {
	const known = "mBank: Autoryzacja karty"

	for name, replacement := range map[string]string{
		"another kind of event":   "mBank: Zwrot karty",
		"a line between the rows": "Strona 2\n\n18:03\n\n" + known,
	} {
		t.Run(name, func(t *testing.T) {
			s := loadSample(t, "testdata/pl-mbank/attachment-2026/cards")
			s.message.Text = strings.Replace(s.message.Text, known, replacement, 1)

			notice, err := Parse(s.message)
			if err == nil {
				t.Errorf("got %+v, want an error", notice)
			}
		})
	}
}

// TestMbankBalanceInTitle covers a row without a balance whose title imitates it.
func TestMbankBalanceInTitle(t *testing.T) {
	s := loadSample(t, "testdata/pl-mbank/attachment-2026/transfers")
	s.message.Text = strings.Replace(s.message.Text, "; WPLATA;", "; x; Dost. 9,00 EUR;", 1)

	notice, err := Parse(s.message)
	if err != nil {
		t.Fatal(err)
	}

	if first := notice.Transactions[0]; first.AvailableBalance != "" || first.Message != "x; Dost. 9,00 EUR" {
		t.Errorf("got %+v", first)
	}
}
