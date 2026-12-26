package bmail

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"
)

var czKB = bank{
	id:      "cz-kb",
	domains: []string{"kb.cz", "kbinfo.cz"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^(?:Příchozí|Odchozí) platba\n+Částka a měna$`),
			parse: czKBTwice(czKBNotice, regexp.MustCompile(`(?m)^(?:Incoming|Outgoing) payment$`)),
		},
		{
			name:  "kb-plus",
			mark:  regexp.MustCompile(`(?m)^Přijali jsme platbu .+ na Váš účet$`),
			parse: czKBTwice(czKBPlus, regexp.MustCompile(`(?m)^We have received the payment `)),
		},
	},
}

// czKBTwice reads a mail that states its movements in Czech and then the same
// ones in English, from the first English heading on. The copy can be missing,
// but it cannot say anything else.
func czKBTwice(l layout, english *regexp.Regexp) func(string, *time.Location) ([]Transaction, error) {
	return func(text string, zone *time.Location) ([]Transaction, error) {
		place := english.FindStringIndex(text)
		if place == nil {
			return l.read(text, zone)
		}

		transactions, err := l.read(text[:place[0]], zone)
		if err != nil {
			return nil, err
		}

		copies, err := l.read(text[place[0]:], zone)
		if err != nil {
			return nil, fmt.Errorf("the English copy: %w", err)
		}

		same := slices.EqualFunc(transactions, copies, func(original, translated Transaction) bool {
			translated.Description = original.Description

			return translated == original
		})
		if !same {
			return nil, errors.New("the English copy states other movements")
		}

		return transactions, nil
	}
}

var czKBDirections = map[string]string{
	"Příchozí platba": "+", "Incoming payment": "+",
	"Odchozí platba": "-", "Outgoing payment": "-",
}

var czKBStates = map[string]Status{
	"Zaúčtováno": Booked, "Booked": Booked,
	"Zamítnuto": Rejected, "Rejected": Rejected,
}

// czKBNotice can hold more movements. The payer writes the name, and knows the
// account of the client.
//
// shortcut: a name that closes the movement and opens another one with that
// account is longer than the 70 characters of a SEPA name. If a longer one comes
// over more lines, refuse mails with more than one movement.
var czKBNotice = layout{
	heading: regexp.MustCompile(`(?m)\A(Příchozí platba|Odchozí platba|Incoming payment|Outgoing payment)$`),
	open: func(m *movement, head []string) error {
		m.Description = head[1]
		m.direction = czKBDirections[head[1]]

		return nil
	},
	many:  true,
	style: stacked,
	labels: []label{
		{"Částka a měna|Amount and currency", value, (*movement).amount},
		{"Číslo vašeho účtu|Your account number", shared, (*movement).account},
		{"Číslo protiúčtu|Counteraccount number", value, (*movement).otherAccount},
		{"Jméno protiúčtu|Counteraccount name", payer, (*movement).otherName},
		{"Datum splatnosti|Due date", value, czKBDay},
		{"Stav platby|Status of the payment", value, czKBState},
		{"Variabilní symbol|Variable symbol", value, (*movement).vs},
		{"Konstantní symbol|Constant symbol", value, (*movement).ks},
		{"Specifický symbol|Specific symbol", value, (*movement).ss},

		// Nobody showed what follows a message, so its first line is read and a
		// movement below it is refused.
		{"Zpráva pro příjemce|Message for beneficiary", end, (*movement).message},
	},
}

func czKBState(m *movement, text string) error {
	status, ok := czKBStates[text]
	if !ok {
		return fmt.Errorf("%q is unknown", text)
	}

	m.Status = status

	return nil
}

// czKBPlus reports only credits.
var czKBPlus = layout{
	heading: regexp.MustCompile(
		`(?m)\A(?:Přijali jsme platbu (.+) na Váš účet|We have received the payment (.+) to your account)$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "+"

		return m.amount(head[1] + head[2])
	},
	style: stacked,
	labels: []label{
		{"Splatnost:|Due date:", value, czKBDay},
		{"Z účtu|From account", value, (*movement).otherAccount},
		{"Na účet|To account", value, (*movement).account},
		{"Zpráva pro příjemce|Message for beneficiary", payer, (*movement).message},
		{"Variabilní symbol|Variable symbol", value, (*movement).vs},
		{"Konstantní symbol|Constant symbol", value, (*movement).ks},
		{"Specifický symbol|Specific symbol", value, (*movement).ss},
		{"Chcete s něčím poradit?|We are here to help", end, nil},
	},
}

// czKBDay reads "07. 11. 2026" and the English "11-07-2026" of KB+.
func czKBDay(m *movement, text string) error {
	return m.date(text, "2.1.2006", "1-2-2006")
}
