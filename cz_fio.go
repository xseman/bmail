package bmail

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var czFio = bank{
	id:      "cz-fio",
	domains: []string{"fio.cz"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{
			name:  "notice-full",
			mark:  regexp.MustCompile(`(?m)^(?:(?:Dobrý den, )?zůstatek účtu \d+ se |the balance of account \d+ has )`),
			parse: czFioNotice,
		},
		{
			name:  "notice-short",
			mark:  regexp.MustCompile(`(?m)^Účet \d+ příjem `),
			parse: czFioShort.read,
		},
		{
			name:  "notice-balance",
			mark:  regexp.MustCompile(`(?m)^Na účtu \d+ máte nový příjem `),
			parse: czFioBalance.read,
		},
		{
			name:  "notice-legacy",
			mark:  regexp.MustCompile(`(?m)^` + czFioLegacyHeading),
			parse: czFioLegacy.read,
		},
	},
}

var czFioDirections = map[string]string{
	"zvýšil": "+", "increased": "+",
	"snížil": "-", "decreased": "-",
}

var (
	czFioPreview = regexp.MustCompile(`\A\s*Dobrý den, (zůstatek účtu .+?\.) Další parametry (Typ pohybu: (?s:.+))`)

	czFioPreviewLabels = regexp.MustCompile(` (Protistrana|ID pokynu|Variabilní symbol|Specifický symbol|` +
		`Konstantní symbol|Uživatelský symbol|Zpráva pro příjemce|Aktuální zůstatek):`)
)

// czFioNotice also reads the preview in the internet banking, which has the
// whole text on one line.
func czFioNotice(text string, zone *time.Location) ([]Transaction, error) {
	if preview := czFioPreview.FindStringSubmatch(text); preview != nil {
		text = preview[1] + "\n" + czFioPreviewLabels.ReplaceAllString(preview[2], "\n$1:")
	}

	return czFioFull.read(text, zone)
}

var czFioFull = layout{
	heading: regexp.MustCompile(`(?m)\A(?:` +
		`zůstatek účtu (\d+) se ([\d. ]+ v \d+:\d+) (zvýšil|snížil) o (.+)\.|` +
		`the balance of account (\d+) has (increased|decreased) by (.+) on ([\d/]+ at \d+:\d+)\.)$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[1] + head[5]
		m.direction = czFioDirections[head[3]+head[6]]

		return errors.Join(
			m.date(head[2]+head[8], "2.1.2006 v 15:04", "1/2/2006 at 15:04"),
			m.amount(head[4]+head[7]),
		)
	},
	labels: []label{
		{"Typ pohybu|Transaction type", value, (*movement).description},
		{"Protistrana|Counterparty", payer, czFioCounterparty},
		{"ID pokynu|Instruction ID", value, (*movement).bankReference},
		{"Variabilní symbol|Variable symbol", value, (*movement).vs},
		{"Specifický symbol|Specific symbol", value, (*movement).ss},
		{"Konstantní symbol|Constant symbol", value, (*movement).ks},
		{"Uživatelský symbol", payer, nil}, // on a credit the bank fills in the name of the payer
		{"Zpráva pro příjemce|Message for beneficiary", payer, (*movement).message},
		{"Aktuální zůstatek|Current balance", value, (*movement).balance},
		{"Pokud si již nepřejete dostávat tyto informace|If you no longer wish to receive this information", end, nil},
	},
}

// czFioCounterparty reads "2100000007/2010 (Novák, Jan)", or the account alone.
func czFioCounterparty(m *movement, text string) error {
	account, name, err := cutAccount(text)
	if err != nil {
		return err
	}

	m.CounterpartyAccount = account

	if name == "" {
		return nil
	}

	if !strings.HasPrefix(name, "(") || !strings.HasSuffix(name, ")") {
		return fmt.Errorf("%q is no name in brackets", name)
	}

	return m.otherName(name[1 : len(name)-1])
}

// czFioShort and czFioBalance are known from a preview without line breaks. The
// mail has some, so any white space can stand between the parts.
var czFioShort = layout{
	heading: regexp.MustCompile(`(?m)\AÚčet (\d+) příjem (.+) dne ([\d. ]+)\.\s+` +
		`Protistrana: ((?:\d+-)?\d+/\d{4}),\s+zůstatek: (.+),\s+typ: (.+)$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[1]
		m.CounterpartyAccount = head[4]
		m.Description = head[6]
		m.direction = "+"

		return errors.Join(m.amount(head[2]), m.date(head[3], "2.1.2006"), m.balance(head[5]))
	},
}

var czFioBalance = layout{
	heading: regexp.MustCompile(`(?m)\ANa účtu (\d+) máte nový příjem (.+),\s+aktuální zůstatek (.+)$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[1]
		m.direction = "+"

		return errors.Join(m.amount(head[2]), m.balance(head[3]))
	},
}

const czFioLegacyHeading = `(P[řr][íi]jem|V[ýy]daj) na kont[ěe]: (\d+)$`

var czFioLegacy = layout{
	heading: regexp.MustCompile(`(?m)\A` + czFioLegacyHeading),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[2]
		m.direction = "+"

		if strings.HasPrefix(head[1], "V") {
			m.direction = "-"
		}

		return nil
	},
	labels: []label{
		{"Částka", value, (*movement).amount},
		{"VS", value, (*movement).vs},
		{"US", payer, nil}, // the note of the client
		{"Zpráva příjemci", payer, (*movement).message},
		{"Aktuální zůstatek", value, czFioLegacyBalance},
		{"Protiúčet", value, (*movement).otherAccount},
		{"SS", value, (*movement).ss},
		{"KS", value, (*movement).ks},
	},
}

// czFioLegacyBalance reads a balance without a currency also when the amount has
// one: both are in the currency of the account.
func czFioLegacyBalance(m *movement, text string) error {
	sum, err := parseMoney(text)
	if err == nil && sum.currency == "" {
		text += " " + m.Currency
	}

	return m.balance(text)
}
