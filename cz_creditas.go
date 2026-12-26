package bmail

import (
	"errors"
	"fmt"
	"regexp"
	"time"
)

var czCreditas = bank{
	id:      "cz-creditas",
	domains: []string{"creditas.cz"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^zůstatek na účtu \S+ se zvýšil o částku .+ \(Příchozí úhrada\)\. Disponibilní zůstatek `),
			parse: czCreditasParse,
		},
		{
			name:  "notice-hold",
			mark:  regexp.MustCompile(`(?m)^zůstatek na účtu \S+ se snížil o částku .+ \(Blokace\)\. Disponibilní zůstatek `),
			parse: czCreditasParse,
		},
	},
}

// czCreditasField is "- label:", at the start of a line or behind another value.
var czCreditasField = regexp.MustCompile(`(?m)(?:^| )- ([\pL ]+:)`)

func czCreditasParse(text string, zone *time.Location) ([]Transaction, error) {
	return czCreditasNotice.read(czCreditasField.ReplaceAllString(text, "\n$1"), zone)
}

var czCreditasNotice = layout{
	heading: regexp.MustCompile(`(?m)\Azůstatek na účtu (\S+) se (zvýšil|snížil) o částku (.+) ` +
		`\((Příchozí úhrada|Blokace)\)\. Disponibilní zůstatek [\d.]+ [\d:]+ je (.+)\.$`),
	open: func(m *movement, head []string) error {
		switch head[2] + " " + head[4] {
		case "zvýšil Příchozí úhrada":
			m.Status, m.direction = Booked, "+"
		case "snížil Blokace":
			m.Status, m.direction = Pending, "-"
		default:
			return fmt.Errorf("%q does not fit a balance that %s", head[4], head[2])
		}

		m.Account = head[1]
		m.Description = head[4]

		return errors.Join(m.amount(head[3]), m.available(head[5]))
	},
	labels: []label{
		{"účet protistrany", value, (*movement).otherAccount},
		{"banka protistrany", value, czCreditasBank},
		{"datum", value, func(m *movement, text string) error { return m.date(text, "2.1.2006 15:04") }},
		{"částka", value, (*movement).amountAgain},
		{"VS", value, (*movement).vs},
		{"KS", value, (*movement).ks},
		{"SS", value, (*movement).ss},
	},
}

var czCreditasCode = regexp.MustCompile(`^\d{4}$`)

// czCreditasBank joins the code of the bank to the account above it.
func czCreditasBank(m *movement, text string) error {
	if m.CounterpartyAccount == "" || !czCreditasCode.MatchString(text) {
		return fmt.Errorf("%q is no bank code of an account", text)
	}

	m.CounterpartyAccount += "/" + text

	return nil
}
