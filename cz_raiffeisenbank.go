package bmail

import (
	"fmt"
	"regexp"
	"strings"
)

var czRaiffeisenbank = bank{
	id:      "cz-raiffeisenbank",
	domains: []string{"rb.cz"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^` + czRaiffeisenbankHeading + `příchozí platba:$`),
			parse: czRaiffeisenbankCredit.read,
		},
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^` + czRaiffeisenbankHeading + `odchozí platba:$`),
			parse: czRaiffeisenbankDebit.read,
		},
		{
			name: "notice-card",
			mark: regexp.MustCompile(`(?m)^(?:` + czRaiffeisenbankHeading + `odchozí karetní transakce:$|` +
				`Pohyb na účtě\n+Datum a čas .+\n+Částka v měně účtu .+\n+Typ pohybu +Platba kartou$)`),
			parse: czRaiffeisenbankCard.read,
		},
	},
}

const czRaiffeisenbankHeading = `na účtě byla provedena následující `

var (
	czRaiffeisenbankCredit = czRaiffeisenbankPayment("příchozí", "+", "Na účet", "Z účtu")
	czRaiffeisenbankDebit  = czRaiffeisenbankPayment("odchozí", "-", "Z účtu", "Na účet")
)

// czRaiffeisenbankPayment is the notice of one direction, which decides whose
// account stands under which label.
func czRaiffeisenbankPayment(word, direction, own, other string) layout {
	return layout{
		heading: regexp.MustCompile(`(?m)\A` + czRaiffeisenbankHeading + word + ` platba:$`),
		open: func(m *movement, _ []string) error {
			m.Status = Booked
			m.direction = direction

			return nil
		},
		style: spaced,
		labels: []label{
			{"Datum a čas", value, czRaiffeisenbankDate},
			{own, value, czRaiffeisenbankOwn},
			{"Částka v měně účtu", value, (*movement).amount},
			{"Původní částka a měna", value, (*movement).original},
			{"Kurz", value, nil},
			{"Kategorie pohybu", value, nil},
			{"Typ pohybu", value, (*movement).description},
			{other, payer, czRaiffeisenbankOther},
			{"Variabilní symbol", value, (*movement).vs},
			{"Konstantní symbol", value, (*movement).ks},
			{"Specifický symbol", value, (*movement).ss},
			{"Zpráva pro příjemce", payer, (*movement).message},
			{"Zpráva pro mne", payer, nil},
			{"Disponibilní zůstatek po pohybu", value, (*movement).available},
		},
	}
}

// czRaiffeisenbankCard also reads a mail that has only its title above the
// fields.
var czRaiffeisenbankCard = layout{
	heading: regexp.MustCompile(`(?m)\A(?:(?:Pohyb na účtě\n+)?` + czRaiffeisenbankHeading + `odchozí karetní transakce:|Pohyb na účtě)$`),
	open: func(m *movement, _ []string) error {
		m.Status = Booked
		m.direction = "-"

		return nil
	},
	style: spaced,
	labels: []label{
		{"Datum a čas", value, czRaiffeisenbankDate},
		{"Účet", value, czRaiffeisenbankOwn},
		{"Debetní karta", value, (*movement).card},
		{"Částka v měně účtu", value, (*movement).amount},
		{"Původní částka a měna", value, (*movement).original},
		{"Kurz", value, nil},
		{"Kategorie pohybu", value, nil},
		{"Typ pohybu", value, (*movement).description},
		{"Konstantní symbol", value, (*movement).ks},
		{"Detaily", payer, (*movement).otherName},
		{"Disponibilní zůstatek po pohybu", value, (*movement).available},
	},
}

// czRaiffeisenbankDate reads "19. 08. 2026 04:41", or the ISO form, which one
// mail printed three times: "2026-10-20T14:23. 2026-10-20T14:23. ...".
func czRaiffeisenbankDate(m *movement, text string) error {
	if first, _, _ := strings.Cut(text, ". "); strings.Contains(first, "T") {
		text = first
	}

	return m.date(text, "2.1.2006 15:04", "2006-01-02T15:04")
}

func czRaiffeisenbankOwn(m *movement, text string) (err error) {
	m.Account, _, err = cutAccount(text)
	return err
}

// czRaiffeisenbankOther reads the account with the name glued to it. More lines
// hold a label that nobody described, and nothing divides an IBAN from a name in
// capitals.
func czRaiffeisenbankOther(m *movement, text string) (err error) {
	m.CounterpartyAccount, m.CounterpartyName, err = cutAccount(text)

	if err == nil && (strings.Contains(text, "\n") || !strings.Contains(m.CounterpartyAccount, "/")) {
		err = fmt.Errorf("%q is no account with a name", text)
	}

	return err
}
