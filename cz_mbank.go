package bmail

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var czMbank = bank{
	id:      "cz-mbank",
	domains: []string{"mbank.cz"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{name: "daily-table", mark: czMbankDay, parse: czMbankTable},
	},
}

var (
	czMbankDay = regexp.MustCompile(`(?m)^E-mailová notifikace ze dne: ([\d.]+)$`)
	czMbankRow = regexp.MustCompile(`(?m)^(\d{2}:\d{2})\s+mBank: (.+)$`)

	// What is left of a row that czMbankRow does not match.
	czMbankLeft = regexp.MustCompile(`(?m)^\d{1,2}:\d{2}\b.*|.*mBank:.*`)

	czMbankLogin = regexp.MustCompile(`^Potvrzeni o uspesnem prihlaseni Internetoveho bankovnictvi\. ` +
		`Datum a hodina udalosti: [\d-]+ [\d:]+\.$`)
)

// czMbankFunds closes a row. The text of the other side stands above it, so a
// greedy match leaves the last one, which is the one of the bank.
const czMbankFunds = `Dostup\.zust: ?(?P<available>[^;]+); Vlast\.prostr: ?[^;]+\.$`

// czMbankKinds are the rows that report a movement. The groups are named after
// the fields in czMbankMovement.
var czMbankKinds = []struct {
	row       *regexp.Regexp
	direction string
	status    Status
}{
	{
		regexp.MustCompile(`^(?P<description>Prichozi platba) z uc\. (?P<other>\S+) na uc\. (?P<account>\d+) ` +
			`castka (?P<amount>[^;]+); (?:AV:)?(?P<message>.*); ` + czMbankFunds),
		"+", Booked,
	},
	{
		regexp.MustCompile(`^(?P<description>Odchozi platba) z uc\. (?P<account>\d+) na uc\. (?P<other>\S+) ` +
			`castka (?P<amount>[^;]+); (?:AV:)?(?P<message>.*); ` + czMbankFunds),
		"-", Booked,
	},
	{
		regexp.MustCompile(`^(?P<description>Odchozi platba - Provedeno Inkaso/SIPO) z uctu (?P<account>\d+) ` +
			`na ucet (?P<other>\S+) +castka: (?P<amount>[^;]+?) ` + czMbankFunds),
		"-", Booked,
	},
	{
		regexp.MustCompile(`^(?P<description>Prich\. okamzita platba) od(?P<name>.*), z (?P<other>\S+) ` +
			`castka (?P<amount>[^;]+); na uc\. (?P<account>\d+) ; dispo: (?P<available>[^;]+)\.$`),
		"+", Booked,
	},
	{
		regexp.MustCompile(`^(?P<description>Odch\. okamzita platba) pro(?P<name>.*), na (?P<other>\S+) ` +
			`castka (?P<amount>[^;]+); z (?P<account>\d+) dispo: (?P<available>[^;]+)\.$`),
		"-", Booked,
	},
	{
		regexp.MustCompile(`^Na Vas ucet (?P<account>\d+) prislo: (?P<amount>.+?) AV:(?P<message>.*); ` + czMbankFunds),
		"+", Booked,
	},
	{
		regexp.MustCompile(`^Z Vaseho uc\. (?P<account>\d+) odeslo: (?P<amount>.+?) AV:(?P<message>.*); ` + czMbankFunds),
		"-", Booked,
	},
	{
		regexp.MustCompile(`^(?P<description>Trvaly prikaz /inkaso) pro (?P<name>.+), castka (?P<amount>[^;]+) nebyl proveden\. ` +
			`Pokus o provedeni platby budeme opakovat \d+ dny\.$`),
		"-", Rejected,
	},
}

// czMbankTable reads the events of one day. A row that nobody described is an
// error, it can be a payment.
//
// shortcut: in plain text a name with a line break can end its row as the bank
// does, the same as in plMbankTable.
func czMbankTable(text string, zone *time.Location) ([]Transaction, error) {
	place := czMbankDay.FindStringSubmatchIndex(text)
	day, table := text[place[2]:place[3]], text[place[1]:]

	// A row above the day is there when the bank rewords the line with the day and
	// a name holds the old one.
	if left := czMbankLeft.FindString(text[:place[0]] + czMbankRow.ReplaceAllString(table, "")); left != "" {
		return nil, fmt.Errorf("%q is no whole row", left)
	}

	rows := czMbankRow.FindAllStringSubmatch(table, -1)
	if len(rows) == 0 {
		return nil, fmt.Errorf("no row for %s", day)
	}

	transactions := []Transaction{}

	for _, row := range rows {
		if czMbankLogin.MatchString(row[2]) {
			continue
		}

		m := movement{zone: zone}

		if err := m.date(day+" "+row[1], "2.1.2006 15:04"); err != nil {
			return nil, err
		}

		if err := czMbankMovement(&m, row[2]); err != nil {
			return nil, fmt.Errorf("the row of %s: %w", row[1], err)
		}

		transactions = append(transactions, m.Transaction)
	}

	return transactions, nil
}

func czMbankMovement(m *movement, row string) error {
	fields := map[string]string{}

	for _, kind := range czMbankKinds {
		parts := kind.row.FindStringSubmatch(row)
		if parts == nil {
			continue
		}

		m.direction, m.Status = kind.direction, kind.status

		for i, name := range kind.row.SubexpNames() {
			fields[name] = strings.TrimSpace(parts[i])
		}
	}

	if len(fields) == 0 {
		return fmt.Errorf("%q is unknown", row)
	}

	for _, field := range []label{
		{"amount", value, (*movement).amount},
		{"available", value, (*movement).available},
		{"account", value, (*movement).account},
		{"other", value, (*movement).otherAccount},
		{"name", value, (*movement).otherName},
		{"message", value, (*movement).message},
		{"description", value, (*movement).description},
	} {
		if fields[field.names] == "" {
			continue
		}

		if err := field.set(m, fields[field.names]); err != nil {
			return fmt.Errorf("%s: %w", field.names, err)
		}
	}

	return m.finish()
}
