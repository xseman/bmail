package bmail

import (
	"strings"
	"testing"
)

// TestPKOBPSecondBalance keeps a title with a line break from writing the balance.
func TestPKOBPSecondBalance(t *testing.T) {
	s := loadSample(t, "testdata/pl-pkobp/table/credit")
	s.message.Text = strings.Replace(s.message.Text, "FX100000001", "x\nStan konta po operacji: +99999,00 PLN\n", 1)

	notice, err := Parse(s.message)
	if err == nil {
		t.Errorf("got %+v, want an error", notice.Transactions)
	}
}
