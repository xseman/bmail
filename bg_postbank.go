package bmail

import (
	"errors"
	"regexp"
	"strings"
)

var bgPostbank = bank{
	id:      "bg-postbank",
	domains: []string{"postbank.bg"},
	zone:    mustZone("Europe/Sofia"),
	formats: []format{
		{
			name:  "card",
			mark:  regexp.MustCompile(`Успешна трансакция с кредитна карта от Пощенска банка `),
			parse: bgPostbankCard.read,
		},
	},
}

// bgPostbankCard reads the Bulgarian sentence. An English one can follow, about
// the same payment.
var bgPostbankCard = layout{
	heading: regexp.MustCompile(`(?m)\AУспешна (трансакция с кредитна карта) от Пощенска банка .+? (XX-\d{4}) ` +
		`на стойност ([\d ,.]+ [A-Z]{3}) в ((?s:.+)) на ([\d.]+ [\d:]+)$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.Description = head[1]
		m.Card = head[2]
		m.CounterpartyName = head[4]

		if strings.Contains(head[4], "\n") {
			return errors.New("the merchant has more lines, nothing says which date is the bank's")
		}

		return errors.Join(m.amount(head[3]), m.date(head[5], "2.1.2006 15:04:05"))
	},
}
