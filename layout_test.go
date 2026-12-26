package bmail

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

// testLayout has every kind of label.
var testLayout = layout{
	heading: regexp.MustCompile(`(?m)\Amovement (credit|debit)$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = map[string]string{"credit": "+", "debit": "-"}[head[1]]

		return nil
	},
	many: true,
	labels: []label{
		{"Contract", shared, nil},
		{"Částka|Amount", value, (*movement).amount},
		{"Other account", value, (*movement).otherAccount},
		{"Name", payer, (*movement).otherName},
		{"Message", payer, (*movement).message},
		{"Balance|Balance:", value, (*movement).balance},
		{"Regards$", end, nil},
	},
}

func summary(transactions []Transaction) string {
	var lines []string

	for _, transaction := range transactions {
		lines = append(lines, strings.Join([]string{
			string(transaction.Amount),
			transaction.CounterpartyAccount,
			transaction.CounterpartyName,
			transaction.Message,
			string(transaction.Balance),
		}, "|"))
	}

	return strings.Join(lines, "; ")
}

func TestLayoutRead(t *testing.T) {
	one := testLayout
	one.many = false

	stackedLayout, spacedLayout := one, one
	stackedLayout.style = stacked
	spacedLayout.style = spaced

	for name, test := range map[string]struct {
		layout layout
		text   string
		want   string // empty means an error
	}{
		"text before the heading is no movement": {
			testLayout, "Amount: 5 EUR\nmovement credit\nAmount: 1 EUR", "1.00||||",
		},
		"labels without case and diacritics": {
			testLayout, "movement debit\nCASTKA: 1 EUR", "-1.00||||",
		},
		"message over lines, labels of the bank stay in it": {
			testLayout,
			"movement credit\nAmount: 1 EUR\nMessage: a\n\nOther account: 9\nb\nBalance: 3 EUR",
			"1.00|||a\n\nOther account: 9\nb|3.00",
		},
		"the footer is not in the message": {
			testLayout, "movement credit\nAmount: 1 EUR\nMessage: a\nRegards,\nBank", "1.00|||a|",
		},
		"the other side says goodbye too": {
			testLayout, "movement credit\nAmount: 1 EUR\nMessage: a\nRegards Jana\nBalance: 3 EUR\nRegards", "1.00|||a\nRegards Jana|3.00",
		},
		"heading in the message of a closed movement": {
			testLayout,
			"movement credit\nAmount: 1 EUR\nMessage: a\nmovement credit\nBalance: 3 EUR",
			"1.00|||a\nmovement credit|3.00",
		},
		"two movements": {
			testLayout,
			"movement credit\nContract: 1\nAmount: 1 EUR\nMessage: a\nBalance: 3 EUR\n" +
				"movement debit\nContract: 1\nAmount: 2 EUR\nBalance: 1 EUR",
			"1.00|||a|3.00; -2.00||||1.00",
		},
		"two movements without text of the other side": {
			testLayout, "movement credit\nAmount: 1 EUR\nmovement credit\nAmount: 2 EUR", "1.00||||; 2.00||||",
		},
		"stacked, with empty values and colons": {
			stackedLayout,
			"movement credit\nAmount:\n\n1 EUR\nOther account\nName\nJana\nMessage\na\nBalance\n3 EUR",
			"1.00||Jana|a|3.00",
		},
		"stacked, a label with its value in the text of the other side": {
			stackedLayout,
			"movement credit\nAmount\n1 EUR\nName\nMessage: x\nMessage\nBalance 9\nMessage: a\nBalance: 3 EUR",
			"1.00||Message: x|Balance 9\nMessage: a|3.00",
		},
		"spaced": {
			spacedLayout, "movement credit\nAmount  1 EUR\nOther account 1/0800\nMessage a: b", "1.00|1/0800||a: b|",
		},

		"no heading":             {testLayout, "Amount: 1 EUR", ""},
		"no amount":              {testLayout, "movement credit\nName: a", ""},
		"unreadable amount":      {testLayout, "movement credit\nAmount: x xxx,xx EUR", ""},
		"sign against the words": {testLayout, "movement credit\nAmount: -1 EUR", ""},
		"label above the text of the other side twice": {
			testLayout, "movement credit\nAmount: 1 EUR\nAmount: 2 EUR", "",
		},
		"payer label twice": {
			testLayout, "movement credit\nAmount: 1 EUR\nMessage: a\nMessage: b\nBalance: 3 EUR", "",
		},
		"closing label twice": {
			testLayout, "movement credit\nAmount: 1 EUR\nMessage: a\nBalance: 9 EUR\nBalance: 3 EUR", "",
		},
		"label of the bank below the closing one": {
			testLayout, "movement credit\nAmount: 1 EUR\nName: a\nBalance: 9 EUR\nMessage: b", "",
		},
		"heading in the message of a movement that nothing closes": {
			testLayout, "movement credit\nAmount: 1 EUR\nMessage: a\nmovement credit\nAmount: 2 EUR", "",
		},
		"second movement below a message, without the contract": {
			testLayout,
			"movement credit\nAmount: 1 EUR\nMessage: a\nBalance: 3 EUR\nmovement credit\nAmount: 2 EUR\nBalance: 5 EUR", "",
		},
		"second movement with another contract": {
			testLayout,
			"movement credit\nContract: 1\nAmount: 1 EUR\nMessage: a\nBalance: 3 EUR\n" +
				"movement credit\nContract: 2\nAmount: 2 EUR\nBalance: 5 EUR", "",
		},
		"heading below the footer": {
			testLayout, "movement credit\nAmount: 1 EUR\nRegards\nmovement credit\nAmount: 2 EUR", "",
		},
		"second movement in a format with one": {
			one, "movement credit\nAmount: 1 EUR\nmovement credit\nAmount: 2 EUR", "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			transactions, err := test.layout.read(test.text, time.UTC)
			if got := summary(transactions); got != test.want || (err == nil) != (test.want != "") {
				t.Errorf("got %q, %v, want %q", got, err, test.want)
			}
		})
	}
}

// TestLayoutReadLong hangs when a line costs more the longer the mail is.
// Anyone can send such a mail.
func TestLayoutReadLong(t *testing.T) {
	const lines = 100_000

	message := "movement credit\nAmount: 1 EUR\nMessage: a" + strings.Repeat("\nb", lines)
	movements := strings.Repeat("movement credit\nAmount: 1 EUR\n", lines)

	for _, text := range []string{message, movements} {
		if _, err := testLayout.read(text, time.UTC); err != nil {
			t.Error(err)
		}
	}
}

// TestBeginning keeps the search for a heading from reading a long text to its
// end at each line, which took 13 s for 200 kB.
func TestBeginning(t *testing.T) {
	lines := strings.Repeat("0123456789\n", maxHeading)
	long := strings.Repeat("x", 2*maxHeading)

	for name, test := range map[string]struct {
		text string
		want int
	}{
		"short":                {"a\nb\n", 4},
		"cut at a line end":    {lines, maxHeading - maxHeading%11 - 1},
		"long first line":      {long + "\n" + lines, len(long)},
		"one line, no end":     {long, len(long)},
		"long line further on": {"a\n" + long, 1},
	} {
		if got := len(beginning(test.text)); got != test.want {
			t.Errorf("%s: got %d bytes, want %d", name, got, test.want)
		}
	}
}
