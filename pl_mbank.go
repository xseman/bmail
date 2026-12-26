package bmail

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var plMbank = bank{
	id:      "pl-mbank",
	domains: []string{"mbank.pl"},
	zone:    mustZone("Europe/Warsaw"),
	formats: []format{
		{
			name:  "attachment-2021",
			mark:  regexp.MustCompile(`(?m)^[\d-]+ - Powiadomienie e-mail\n+Operacje$`),
			parse: plMbankTable,
		},
		{
			name:  "attachment-2026",
			mark:  regexp.MustCompile(`(?m)^[\d-]+ - Powiadomienie e-mail\n+Dane banku$`),
			parse: plMbankTable,
		},
	},
}

var (
	plMbankHead = regexp.MustCompile(`(?m)^([\d-]+) - Powiadomienie e-mail\n(?:.*\n)*?Opis operacji\n+`)
	plMbankRow  = regexp.MustCompile(`\A(\d\d:\d\d)\n+(.+)\n*`)
	plMbankLost = regexp.MustCompile(`(?m)^(?:\d\d:\d\d$|mBank: )`)
)

// plMbankTable reads the events of one day, a time and a sentence for each.
//
// shortcut: in plain text a title with line breaks can write an event of its
// own. The bank sends HTML, where Read makes them spaces; when a mail in plain
// text turns up, the events need something that a payer does not know.
func plMbankTable(text string, zone *time.Location) ([]Transaction, error) {
	head := plMbankHead.FindStringSubmatchIndex(text)
	if head == nil {
		return nil, errors.New("no table of events")
	}

	day := text[head[2]:head[3]]
	rows := text[head[1]:]

	if !plMbankRow.MatchString(rows) {
		return nil, errors.New("no event in the table")
	}

	transactions := []Transaction{}

	for {
		row := plMbankRow.FindStringSubmatch(rows)
		if row == nil {
			break
		}

		found, err := plMbankEvent(day+" "+row[1]+" "+row[2], zone)
		if err != nil {
			return nil, err
		}

		transactions = append(transactions, found...)
		rows = rows[len(row[0]):]
	}

	if plMbankLost.MatchString(rows) {
		return nil, errors.New("an event below the end of the table")
	}

	return transactions, nil
}

const plMbankSum = `([\d ]+,\d\d [A-Z]{3})`

var plMbankLogin = regexp.MustCompile(
	`\A\S+ \S+ mBank: Potwierdzenie poprawnego logowania do kanalu \S+\. Data i godzina zdarzenia: [\d-]+ [\d:]+\.$`)

// plMbankEvent reads "2026-10-04 12:00 mBank: ...".
func plMbankEvent(event string, zone *time.Location) ([]Transaction, error) {
	switch {
	case plMbankTransfer.heading.MatchString(event):
		return plMbankTransfer.read(event, zone)
	case plMbankCard.heading.MatchString(event):
		return plMbankCard.read(event, zone)
	case plMbankLogin.MatchString(event):
		return noMovement(event, zone)
	default:
		return nil, fmt.Errorf("the event %q is unknown", event)
	}
}

// plMbankTransfer ends with the available balance or, without one, with ";", so
// a balance in the title cannot pass for it.
var plMbankTransfer = layout{
	heading: regexp.MustCompile(`\A(\S+ \S+) mBank: (Przelew (?:przych|wych)\.) z rach\. (\S+) na rach\. (\S+) ` +
		`kwota ` + plMbankSum + ` (od|dla) (.+?);(.*);(?: Dost\. (-?` + plMbankSum + `))?$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Description = head[2]
		m.CounterpartyName = head[7]
		m.Message = strings.TrimSpace(head[8])

		switch head[2] + head[6] {
		case "Przelew przych.od":
			m.direction = "+"
			m.CounterpartyAccount, m.Account = head[3], head[4]

		case "Przelew wych.dla":
			m.direction = "-"
			m.Account, m.CounterpartyAccount = head[3], head[4]

		default:
			return fmt.Errorf("%s with %q", head[2], head[6])
		}

		err := errors.Join(m.date(head[1], "2006-01-02 15:04"), m.amount(head[5]))
		if err != nil || head[9] == "" {
			return err
		}

		return m.available(head[9])
	},
}

var plMbankCard = layout{
	heading: regexp.MustCompile(`\A(\S+ \S+) mBank: (?:(Odmowa autoryzacji) (\S+): [^.]+\. (.+)\. Naleznosc|` +
		`(Autoryzacja karty) (\S+): (.+)\. Kwota): ` + plMbankSum + `\. Dostepne: (-?` + plMbankSum + `)\.$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		if head[2] != "" {
			m.Status = Rejected
		}

		m.direction = "-"
		m.Description = head[2] + head[5]
		m.Card = head[3] + head[6]
		m.CounterpartyName = head[4] + head[7]

		return errors.Join(m.date(head[1], "2006-01-02 15:04"), m.amount(head[8]), m.available(head[9]))
	},
}
