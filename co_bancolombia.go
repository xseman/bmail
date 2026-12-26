package bmail

import (
	"errors"
	"regexp"
	"strings"
)

var coBancolombia = bank{
	id:      "co-bancolombia",
	domains: []string{"notificacionesbancolombia.com"},
	zone:    mustZone("America/Bogota"),
	formats: []format{
		{
			name:  "alert",
			mark:  regexp.MustCompile(`Bancolombia: Compraste (?:COP|\$)\d`),
			parse: coBancolombiaPurchase.read,
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`Bancolombia: Recibiste una transferencia por `),
			parse: coBancolombiaIncoming.read,
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`Bancolombia: Transferiste (?:COP|\$)\d`),
			parse: coBancolombiaOutgoing.read,
		},
	},
}

// The other side can write a whole ending of the sentence into its name, so the
// name goes on to the last one.
const (
	coBancolombiaSum  = `((?:COP|\$)[\d.,]+)`
	coBancolombiaTime = `el (\d+/\d+/\d+ a las \d+:\d+)\.`
)

var coBancolombiaPurchase = layout{
	heading: regexp.MustCompile(`\ABancolombia: (Compraste) ` + coBancolombiaSum +
		` en ((?s:.+)) con tu T\.Cred (\*\d{4}), ` + coBancolombiaTime),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.Description = head[1]
		m.CounterpartyName = head[3]
		m.Card = head[4]

		return coBancolombiaRead(m, head[2], head[5])
	},
}

var coBancolombiaIncoming = layout{
	heading: regexp.MustCompile(`\ABancolombia: (Recibiste una transferencia) por ` + coBancolombiaSum +
		` de ((?s:.+)) en tu cuenta (\*+\d{4}), ` + coBancolombiaTime),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "+"
		m.Description = head[1]
		m.CounterpartyName = head[3]
		m.Account = head[4]

		return coBancolombiaRead(m, head[2], head[5])
	},
}

var coBancolombiaOutgoing = layout{
	heading: regexp.MustCompile(`\ABancolombia: (Transferiste) ` + coBancolombiaSum +
		` desde tu cuenta (\*+\d{4}) a la cuenta (\*+\d+) ` + coBancolombiaTime),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.Description = head[1]
		m.Account = head[3]
		m.CounterpartyAccount = head[4]

		return coBancolombiaRead(m, head[2], head[5])
	},
}

func coBancolombiaRead(m *movement, sum, moment string) error {
	return errors.Join(
		m.amount(strings.Replace(sum, "$", "COP ", 1)),
		m.date(moment, "2/1/2006 a las 15:04", "2/1/06 a las 15:04"),
	)
}
