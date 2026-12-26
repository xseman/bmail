package bmail

import (
	"regexp"
	"strings"
)

var czUnicredit = bank{
	id:      "cz-unicredit",
	domains: []string{"unicreditgroup.cz", "unicreditbank.cz", "unicredit.eu"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{name: "notice", mark: regexp.MustCompile(`(?m)^` + czUnicreditHeading), parse: czUnicreditNotice.read},
	},
}

const czUnicreditHeading = `na Vašem účtu č\. (\S+) \([A-Z]{3}\)(?: .+)? právě proběhla transakce s následujícími údaji:$`

var czUnicreditNotice = layout{
	heading: regexp.MustCompile(`(?m)\A` + czUnicreditHeading),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[1]

		return nil
	},
	labels: []label{
		{"Částka", value, czUnicreditAmount},
		{"Číslo účtu protistrany", value, (*movement).otherAccount},
		{"Název účtu protistrany", payer, (*movement).otherName},
		{"Variabilní symbol", value, (*movement).vs},
		{"Specifický symbol", value, (*movement).ss},
		{"Detaily transakce", payer, (*movement).message},
		{"Datum", value, func(m *movement, text string) error { return m.date(text, "2.1.2006 15:04:05") }},
		{"S pozdravem$", end, nil},
	},
}

// czUnicreditAmount takes a sum without a sign for a credit and one with a minus
// for a debit. No words of the bank tell the direction and no debit was seen, see
// docs/banks/cz-unicredit.md.
func czUnicreditAmount(m *movement, text string) error {
	if !strings.HasPrefix(text, "-") {
		m.direction = "+"
	}

	return m.amount(text)
}
