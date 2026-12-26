package bmail

import (
	"errors"
	"fmt"
	"regexp"
)

var czCeskasporitelna = bank{
	id:      "cz-ceskasporitelna",
	domains: []string{"csas.cz"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^` + czCeskasporitelnaHeading),
			parse: czCeskasporitelnaNotice.read,
		},
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^dostupný zůstatek na Vašem účtu [\d-]+\s+k [\d.]+ [\d:]+ je `),
			parse: noMovement,
		},
		{
			name:  "card",
			mark:  regexp.MustCompile(`(?m)^potvrzujeme platbu kartou \d+ ve výši `),
			parse: czCeskasporitelnaCard.once(regexp.MustCompile(`(?m)^potvrzujeme platbu kartou `)),
		},
	},
}

const czCeskasporitelnaHeading = `(?:na účet (?:.+ )?(\d\S*/\d{4}) (?:právě )?(?:dorazila|přišla)|` +
	`z účtu (?:.+ )?(\d\S*/\d{4}) odešla) platba ve výši (.+?) ?\.$`

var czCeskasporitelnaNotice = layout{
	heading: regexp.MustCompile(`(?m)\A` + czCeskasporitelnaHeading),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[1] + head[2]
		m.direction = "+"

		if head[2] != "" {
			m.direction = "-"
		}

		return m.amount(head[3])
	},
	style: spaced,
	labels: []label{
		{"Na účtu je nově k dispozici|Na účtu zůstává k dispozici", value, czCeskasporitelnaAvailable},
		{"Datum a čas platby", value, func(m *movement, text string) error { return m.date(text, "2.1.2006 15:04") }},
		{"Směr platby", value, czCeskasporitelnaDirection},
		{"Číslo účtu", value, (*movement).account},
		{"Číslo účtu protistrany", value, (*movement).otherAccount},
		{"Z účtu", value, czCeskasporitelnaFrom},
		{"Název protiúčtu|Název protistrany", payer, (*movement).otherName},
		{"Na účet", value, czCeskasporitelnaTo},
		{"Částka v měně transakce", value, (*movement).original},
		{"Částka v měně účtu", value, (*movement).amountAgain},
		{"Variabilní symbol", value, (*movement).vs},
		{"Konstantní symbol", value, (*movement).ks},
		{"Specifický symbol", value, (*movement).ss},
		{"Zpráva pro příjemce", payer, (*movement).message},
		{"Bezpečí Vašich peněz je pro nás|Jsme tu pro Vás", end, nil},
	},
}

// czCeskasporitelnaCard confirms a payment by card, not its booking.
var czCeskasporitelnaCard = layout{
	heading: regexp.MustCompile(`(?m)\Apotvrzujeme platbu kartou (\d+) ve výši (.+?) ze dne ([\d. ]+) u (.+?) ?\.$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.Card = head[1]
		m.CounterpartyName = head[4]

		return errors.Join(m.amount(head[2]), m.date(head[3], "2.1.2006"))
	},
	style: spaced,
	labels: []label{
		{"Na účtu", value, czCeskasporitelnaCardAccount},
	},
}

var (
	czCeskasporitelnaBalance = regexp.MustCompile(`^(.+?)(?: \(včetně kontokorentu .+\))? ?\.$`)
	czCeskasporitelnaMasked  = regexp.MustCompile(`^[xX ,]+(?: Kč)?$`)
	czCeskasporitelnaOwn     = regexp.MustCompile(`^(?:.+ )?([\d-]+) je k dispozici (.+)$`)
)

// czCeskasporitelnaAvailable reads the end of a sentence. People mask the
// balance before they show the mail to anyone.
func czCeskasporitelnaAvailable(m *movement, text string) error {
	parts := czCeskasporitelnaBalance.FindStringSubmatch(text)
	if parts == nil {
		return fmt.Errorf("%q is no balance", text)
	}

	if czCeskasporitelnaMasked.MatchString(parts[1]) {
		return nil
	}

	return m.available(parts[1])
}

func czCeskasporitelnaCardAccount(m *movement, text string) error {
	parts := czCeskasporitelnaOwn.FindStringSubmatch(text)
	if parts == nil {
		return fmt.Errorf("%q is no account with its balance", text)
	}

	m.Account = parts[1]

	return czCeskasporitelnaAvailable(m, parts[2])
}

func czCeskasporitelnaDirection(m *movement, text string) error {
	if map[string]string{"příchozí": "+", "odchozí": "-"}[text] != m.direction {
		return fmt.Errorf("%q does not fit the heading", text)
	}

	return nil
}

func czCeskasporitelnaFrom(m *movement, text string) error {
	if m.direction == "-" {
		return m.account(text)
	}

	return m.otherAccount(text)
}

func czCeskasporitelnaTo(m *movement, text string) error {
	if m.direction == "-" {
		return m.otherAccount(text)
	}

	return m.account(text)
}
