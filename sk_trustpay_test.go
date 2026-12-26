package bmail

import (
	"strings"
	"testing"
)

// TestTrustpayNameEndsItsQuotes covers a gateway that would not escape the name
// of the payer: a name written twice must not change the sum.
func TestTrustpayNameEndsItsQuotes(t *testing.T) {
	s := loadSample(t, "testdata/sk-trustpay/notification/transfer")
	forged := strings.Replace(s.message.Text, "TestAccount", `x","Amount":"9999.00`, 1)

	notice, err := Parse(Message{Text: forged})
	if err == nil {
		t.Fatalf("got %+v, want an error", notice)
	}
}
