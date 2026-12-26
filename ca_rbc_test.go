package bmail

import (
	"strings"
	"testing"
)

// TestRBCSecondTable keeps a merchant with line breaks from writing the table.
func TestRBCSecondTable(t *testing.T) {
	s := loadSample(t, "testdata/ca-rbc/alert/purchase")
	s.message.Text = strings.Replace(s.message.Text, "TIM HORTONS #0000.", "x.\nAccount:\n****9999\nPurchase Amount:\n$1.00\n"+
		"Transaction Date:\nJanuary 1, 2026\nTransaction Description:\nx\nThank you!", 1)

	notice, err := Parse(s.message)
	if err == nil {
		t.Errorf("got %+v, want an error", notice.Transactions)
	}
}
