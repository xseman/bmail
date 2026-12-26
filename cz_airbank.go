package bmail

import (
	"errors"
	"fmt"
	"regexp"
)

var czAirbank = bank{
	id:      "cz-airbank",
	domains: []string{"airbank.cz"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^` + czAirbankChange + `(?:Příchozí|Odchozí) úhrada `),
			parse: czAirbankNotice.read,
		},
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^dostupný zůstatek ke dni [\d.]+ v [\d:]+ na účtu s názvem .+ je `),
			parse: noMovement,
		},
		{
			name:  "notice-card",
			mark:  regexp.MustCompile(`(?m)^` + czAirbankChange + `Platba kartou \(nezaúčtováno\) v `),
			parse: czAirbankCard.read,
		},
	},
}

// czAirbankChange is what every notice opens with, up to the line that says
// what kind of movement it is.
const czAirbankChange = `zůstatek na účtu (?:.+ )?číslo (\S+) se (zvýšil|snížil) o částku (.+?)\. ` +
	`Dostupný zůstatek k [\d.]+ v [\d:]+ je (.+?)\.(?:\s+Dostupný zůstatek včetně kontokorentu je .+)?\n+` +
	`Pro úplnost uvádíme detaily této úhrady:\n+`

// czAirbankSum is the line below the kind of the movement. The name of the other
// side stands above it, so it is what ends the name.
const czAirbankSum = `\n+Částka: (.+)$`

var czAirbankNotice = layout{
	heading: regexp.MustCompile(`(?m)\A` + czAirbankChange + `((?:Příchozí|Odchozí) úhrada (?s:.+?))` + czAirbankSum),
	open: func(m *movement, head []string) error {
		// Apart from the heading: a line without an account must end as an error,
		// not leave the place to a heading in the message of the payer.
		other := czAirbankOther.FindStringSubmatch(head[5])
		if other == nil {
			return fmt.Errorf("%q names no account", head[5])
		}

		m.Status = Booked
		m.Description = other[1] + other[2]
		m.CounterpartyName = other[3]
		m.CounterpartyAccount = other[4]

		if other[1] != "" {
			return czAirbankOpen(m, head, "zvýšil")
		}

		return czAirbankOpen(m, head, "snížil")
	},
	labels: czAirbankLabels,
}

var czAirbankOther = regexp.MustCompile(
	`(?s)^(?:(Příchozí úhrada) z účtu|(Odchozí úhrada) na účet)(?: (.+))? číslo (\S+)$`)

// czAirbankCard is a card payment that is not booked yet, although the first
// sentence says that the balance fell.
var czAirbankCard = layout{
	heading: regexp.MustCompile(`(?m)\A` + czAirbankChange + `(Platba kartou \(nezaúčtováno\)) v (.+)` + czAirbankSum),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.Description = head[5]
		m.CounterpartyName = head[6]

		return czAirbankOpen(m, head, "snížil")
	},
	labels: czAirbankLabels,
}

var czAirbankLabels = []label{
	{"Částka", taken, nil},
	{"Karta", value, (*movement).card},
	{"Datum zaúčtování|Datum provedení", value, czAirbankDate},
	{"Variabilní symbol", value, (*movement).vs},
	{"Konstantní symbol", value, (*movement).ks},
	{"Specifický symbol", value, (*movement).ss},
	{"Zpráva pro příjemce", payer, (*movement).message},
	{"Zpráva pro plátce", payer, nil},
	{"Kód transakce", value, (*movement).bankReference},
	{"Nechceme, aby Vás naše upozornění", end, nil},
}

// czAirbankOpen reads czAirbankChange and czAirbankSum. The verb must fit the kind
// of the movement.
func czAirbankOpen(m *movement, head []string, verb string) error {
	if head[2] != verb {
		return fmt.Errorf("%q does not fit a balance that %s", m.Description, head[2])
	}

	m.Account = head[1]
	m.direction = map[string]string{"zvýšil": "+", "snížil": "-"}[verb]

	return errors.Join(m.amount(head[3]), m.available(head[4]), m.amountAgain(head[len(head)-1]))
}

func czAirbankDate(m *movement, text string) error {
	return m.date(text, "2.1.2006")
}
