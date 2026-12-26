package bmail

import (
	"errors"
	"regexp"
)

// The words are the same since the bank changed the layout in December 2026,
// only the title above the greeting is gone.
var plPKOBP = bank{
	id:      "pl-pkobp",
	domains: []string{"pkobp.pl"},
	zone:    mustZone("Europe/Warsaw"),
	formats: []format{
		{
			name:  "table",
			mark:  regexp.MustCompile(`(?m)^(?:Uznanie|Obciążenie) konta\n+Dzień dobry,$`),
			parse: plPKOBPMovement.once(plPKOBPRow, plPKOBPLeft),
		},
		{
			name:  "table",
			mark:  regexp.MustCompile(`(?m)^Blokada kwoty na koncie .+\n+Dzień dobry,$`),
			parse: plPKOBPHold.once(plPKOBPLeft),
		},
		{
			name: "card",
			mark: regexp.MustCompile(
				`(?m)^Dzień dobry,\n+(?:na Twoje konto \S+ wpłynęła kwota|Twoje konto \S+ zostało obciążone kwotą) `),
			parse: plPKOBPMovement.once(plPKOBPRow, plPKOBPLeft),
		},
		{
			name:  "card",
			mark:  regexp.MustCompile(`(?m)^Dzień dobry,\n+na koncie \S+ została utworzona blokada kwoty `),
			parse: plPKOBPHold.once(plPKOBPLeft),
		},
	},
}

const (
	plPKOBPSum     = `[\d ]+,\d\d [A-Z]{3}`
	plPKOBPBalance = `\n+Stan konta po (?:transakcji|operacji): ([+-]?` + plPKOBPSum + `)$`
)

var (
	plPKOBPRow  = regexp.MustCompile(`, w tym:\n`)
	plPKOBPLeft = regexp.MustCompile(`(?m)^Stan konta po `)
)

// plPKOBPMovement prints the sum and below it what it consists of. Only one row
// was seen there; how more of them add up is not known, so they are refused.
var plPKOBPMovement = layout{
	heading: regexp.MustCompile(
		`(?m)\A(?:na Twoje konto (\S+) wpłynęła kwota (\+` + plPKOBPSum + `)|` +
			`Twoje konto (\S+) zostało obciążone kwotą (-` + plPKOBPSum + `)), w tym:\n+` +
			`([+-]` + plPKOBPSum + `) (.+?), (?:nadawca|odbiorca): (.*?)(?: ?, tytuł: (.+))?` + plPKOBPBalance),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[1] + head[3]
		m.Description = head[6]
		m.CounterpartyName = head[7]
		m.Message = head[8]

		sum := head[2] + head[4]
		if sum != head[5] {
			return errors.New("the sum differs from its only row")
		}

		return errors.Join(m.amount(sum), m.balance(head[9]))
	},
}

var plPKOBPHold = layout{
	heading: regexp.MustCompile(`(?m)\Ana koncie (\S+) została utworzona blokada kwoty pod transakcję\.\n+` +
		`Kwota: (` + plPKOBPSum + `)\n+(.+)` + plPKOBPBalance),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.Account = head[1]
		m.Description = head[3]

		return errors.Join(m.amount(head[2]), m.balance(head[4]))
	},
}
