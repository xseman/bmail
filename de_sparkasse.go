package bmail

import (
	"errors"
	"regexp"
)

var deSparkasse = bank{
	id:      "de-sparkasse",
	domains: []string{"kontowecker.de"},
	zone:    mustZone("Europe/Berlin"),
	formats: []format{
		{
			name: "umsatzwecker",
			mark: regexp.MustCompile(`auf dem Konto \S+ wurden folgende Umsätze verbucht:`),
			parse: deSparkasseTurnover.once(
				regexp.MustCompile(`(?m)^Guten Tag`),
				regexp.MustCompile(`(?m)^auf dem Konto `),
				regexp.MustCompile(`(?m)^Neuer Saldo: `),
			),
		},
	},
}

// deSparkasseTurnover reads "name: amount" and the balance. A list of more rows
// was not seen and is refused: a name with a line break could have written them.
// The name stands above the sum, so only the greeting right above the sentence
// tells it from one in the name.
var deSparkasseTurnover = layout{
	heading: regexp.MustCompile(`(?m)\AGuten Tag.*\n+auf dem Konto (\*\d+) wurden folgende Umsätze verbucht:\n+` +
		`(.+): (.+)\n+Neuer Saldo: (.+)\n+Mit freundlichen Grüßen$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[1]
		m.CounterpartyName = head[2]

		return errors.Join(m.amount(head[3]), m.balance(head[4]))
	},
}
