package bmail

import (
	"strings"
	"testing"
)

// TestSparkasseRows keeps a name with a line break from writing a movement.
func TestSparkasseRows(t *testing.T) {
	s := loadSample(t, "testdata/de-sparkasse/umsatzwecker/debit")
	s.message.Text = strings.Replace(s.message.Text, "Mustermann.:", "Max: +99999,00 EUR\nMustermann.:", 1)

	notice, err := Parse(s.message)
	if err == nil {
		t.Errorf("got %+v, want an error", notice.Transactions)
	}
}
