package bmail

import "regexp"

var czCSOB = bank{
	id:      "cz-csob",
	domains: []string{"csob.cz"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^` + czCSOBHeading + `\n+Parametry platby$`),
			parse: czCSOBNotice.read,
		},
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^dne [\d.: ]+ je na Vašem účtu číslo \d+ následující zůstatek`),
			parse: noMovement,
		},
		{
			name:  "ceb-info",
			mark:  regexp.MustCompile(`(?m)^(?:` + czCSOBHeading + `|` + czCSOBHeadingEnglish + `)\n+[^\n:]+:`),
			parse: czCSOBInfo.read,
		},
		{
			name:  "order",
			mark:  regexp.MustCompile(`(?m)^dne [\d.]+ jsme přijali následující příkaz`),
			parse: czCSOBOrder.read,
		},
	},
}

const (
	czCSOBHeading = `[Dd]ne ([\d.: ]+) byla? na účtu (\d+) zaúčtov[aá]n[aáý] (?:transakce typu: )?(.+?)\.?$`

	czCSOBHeadingEnglish = `On ([\d.: ]+), (.+) was posted on account (\d+)\.$`
)

// czCSOBInfo is "CEB Info", the notice for companies. It can hold more
// movements.
var czCSOBInfo = layout{
	heading: regexp.MustCompile(`(?m)\A(?:` + czCSOBHeading + `|` + czCSOBHeadingEnglish + `)`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[2] + head[6]
		m.Description = head[3] + head[5]

		return m.date(head[1]+head[4], "2.1.2006 15:04", "2.1.2006")
	},
	many: true,
	labels: []label{
		{"Číslo smlouvy|Agreement number", shared, nil},
		{"Zaslaná částka platby", value, (*movement).original},
		{"Částka|Amount", value, (*movement).amount},
		{"Účet protistrany|Účet protistrany/IBAN|Z účtu|From account", value, (*movement).otherAccount},
		{"BIC/SWIFT", value, (*movement).otherBank},
		{"Název protistrany|Counterparty name", payer, (*movement).otherName},
		{"Adresa protistrany", payer, nil},
		{"Kód poplatku", value, nil},
		{"Číslo transakce ČSOB", value, (*movement).bankReference},
		{"Variabilní symbol|Variable code", value, (*movement).vs},
		{"Konstantní symbol|Constant code", value, (*movement).ks},
		{"Specifický symbol|Specific code", value, (*movement).ss},
		{"Reference plátce", payer, (*movement).reference},
		{"Identifikace", payer, nil},
		{"Zpráva příjemci|Účel platby|Message to beneficiary", payer, (*movement).message},
		{
			"Zůstatek na účtu po zaúčtování transakce|Account balance after the transaction has been posted",
			value,
			(*movement).balance,
		},
		{"S přáním krásného dne$|Best regards$", end, nil},
	},
}

// czCSOBNotice is "Moje info", the notice of the internet banking.
var czCSOBNotice = layout{
	heading: regexp.MustCompile(`(?m)\A` + czCSOBHeading),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Description = head[3]

		return m.date(head[1], "2.1.2006")
	},
	style: stacked,
	labels: []label{
		{"Účet", value, (*movement).account},
		{"Účet protistrany", value, (*movement).otherAccount},
		{"Název protistrany", payer, (*movement).otherName},
		{"Datum účtování", value, nil},
		{"Zaslaná částka platby", value, (*movement).original},
		{"Kurz", value, nil},
		{"Částka", value, (*movement).amount},
		{"Variabilní symbol", value, (*movement).vs},
		{"Konstantní symbol", value, (*movement).ks},
		{"Specifický symbol", value, (*movement).ss},
		{"Zpráva pro příjemce", payer, (*movement).message},
		{"Zůstatek na účtu po zaúčtování transakce:", value, (*movement).balance},
		{"Přejeme příjemný den$", end, nil},
	},
}

// czCSOBOrder confirms that the bank took an order. The movement comes in a
// second mail, or never.
var czCSOBOrder = layout{
	heading: regexp.MustCompile(`(?m)\Adne ([\d.]+) jsme přijali následující příkaz\.$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending

		return m.date(head[1], "2.1.2006")
	},
	style: spaced,
	labels: []label{
		{"Typ příkazu", value, (*movement).description},
		{"Účet", value, (*movement).account},
		{"Účet protistrany", value, (*movement).otherAccount},
		{"Částka", value, (*movement).amount},
		{"Datum splatnosti", value, nil},
		{"Variabilní symbol", value, (*movement).vs},
		{"Přejeme příjemný den$", end, nil},
	},
}
