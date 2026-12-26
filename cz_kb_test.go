package bmail

import (
	"strings"
	"testing"
)

// TestKBEnglishCopy guards against counting a payment twice: no sample of the
// notice shows the copy, a parser written after a real mail describes it.
func TestKBEnglishCopy(t *testing.T) {
	const (
		czech   = "Příchozí platba\nČástka a měna\n2 400,00 CZK\nStav platby\nZaúčtováno\nSpecifický symbol\n77\n"
		english = "Incoming payment\nAmount and currency\n2 400,00 CZK\nStatus of the payment\nBooked\nSpecific symbol\n77\n"
	)

	for name, test := range map[string]struct {
		text string
		want string // empty means an error
	}{
		"same":                     {czech + "\n" + english, "2400.00||||"},
		"two of each":              {czech + czech + english + english, "2400.00||||; 2400.00||||"},
		"another sum":              {czech + strings.Replace(english, "400", "500", 1), ""},
		"another status":           {czech + strings.Replace(english, "Booked", "Rejected", 1), ""},
		"a movement less":          {czech + czech + english, ""},
		"same message":             {czech + "Zpráva pro příjemce\na\n" + english + "Message for beneficiary\na", "2400.00|||a|"},
		"movement below a message": {czech + "Zpráva pro příjemce\na\n" + czech, ""},
	} {
		t.Run(name, func(t *testing.T) {
			notice, err := Parse(Message{Text: test.text})
			if got := summary(notice.Transactions); got != test.want || (err == nil) != (test.want != "") {
				t.Errorf("got %q, %v, want %q", got, err, test.want)
			}
		})
	}
}
