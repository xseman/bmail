package bmail

import (
	"strings"
	"testing"
)

// TestMbankLosesNoRow keeps a row that cannot be read from vanishing among the
// others.
func TestMbankLosesNoRow(t *testing.T) {
	s := loadSample(t, "testdata/cz-mbank/daily-table/five-events")

	for name, change := range map[string][2]string{
		"unknown kind":    {"mBank: Prichozi platba z", "mBank: Zahranicni platba z"},
		"without a time":  {"12:53", ""},
		"without a mark":  {"mBank: Prichozi platba z", "Prichozi platba z"},
		"more in the row": {"Vlast.prostr: 52655,39 CZK.", "Vlast.prostr: 52655,39 CZK. Poplatek 5 CZK"},
	} {
		t.Run(name, func(t *testing.T) {
			text := strings.Replace(s.message.Text, change[0], change[1], 1)

			notice, err := Parse(Message{Text: text})
			if err == nil {
				t.Errorf("got %+v, want an error", notice)
			}
		})
	}
}
