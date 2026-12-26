package bmail

import (
	"errors"
	"regexp"
	"strings"
)

var caRBC = bank{
	id:      "ca-rbc",
	domains: []string{"rbc.com"},
	zone:    mustZone("America/Toronto"),
	formats: []format{
		{
			name:  "alert",
			mark:  regexp.MustCompile(`A (?:deposit|withdrawal) of \$\S+ +was (?:made to|debited from) your bank account `),
			parse: caRBCAccount.read,
		},
		{
			name: "alert",
			mark: regexp.MustCompile(`a purchase of +(?:\$\S+ +)?was made on your RBC Royal Bank credit card account |` +
				`your RBC Royal Bank credit card account \S+ +was credited for `),
			parse: caRBCCard.once(regexp.MustCompile(`(?m)^Account:$`)),
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`A payment for \$\S+ +has been made to your credit card `),
			parse: caRBCPayment.read,
		},
	},
}

// The sentence tells what happened, the table below it holds the values.
const caRBCTable = ` Amount:\n+(\$[\d,.]+)\n+Transaction Date:\n+(\w+ \d+, \d{4})$`

var caRBCAccount = layout{
	heading: regexp.MustCompile(`(?m)\AA (?:(deposit) of \S+ +was made to|(withdrawal) of \S+ +was debited from) ` +
		`your bank account .+\n+Account:\n+(.+)\n+(?:Deposit|Withdrawal)` + caRBCTable),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Description = head[1] + head[2]
		m.Account = head[3]

		m.direction = "+"
		if head[2] != "" {
			m.direction = "-"
		}

		return caRBCRead(m, head[4], head[5])
	},
}

var caRBCPayment = layout{
	heading: regexp.MustCompile(`(?m)\AA (payment) for \S+ +has been made to your credit card .+\n+` +
		`Account:\n+(\*+\d{4})\n+Payment` + caRBCTable),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "+"
		m.Description = head[1]
		m.Card = head[2]

		return caRBCRead(m, head[3], head[4])
	},
}

// caRBCCard reads the table. The bank can leave the account empty, and then also
// the sum in the sentence. The merchant ends the sentence and can write the words
// of the other kind there, so the first ones count.
var caRBCCard = layout{
	heading: regexp.MustCompile(`(?m)\AAs requested, .+? (?:a (purchase) of|account \S+ +was (credited) for) .+\n` +
		`(?:.*\n){0,20}?Account:\n+(?:(\*+\d{4})\n+)?Purchase` + caRBCTable + `\n+Transaction Description:\n+(.+)\n+Thank you!$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"

		if head[2] != "" {
			m.Status = Booked
			m.direction = "+"
		}

		m.Description = head[1] + head[2]
		m.Card = head[3]
		m.CounterpartyName = head[6]

		return caRBCRead(m, head[4], head[5])
	},
}

func caRBCRead(m *movement, sum, day string) error {
	return errors.Join(
		m.amount(strings.Replace(sum, "$", "CAD ", 1)),
		m.date(day, "January 2, 2006"),
	)
}
