package bmail

import "regexp"

var skCSOB = bank{
	id:      "sk-csob",
	domains: []string{"csob.sk"},
	zone:    mustZone("Europe/Bratislava"),
	formats: []format{
		{name: "info24", mark: regexp.MustCompile(`bola na účte SK[\d ]+.* zaúčtovaná suma SEPA platobného príkazu:`), parse: skCSOBInfo24.read},
	},
}

// skCSOBInfo24 can hold more movements, and nothing in them is unknown to a
// payer.
//
// shortcut: a forged balance, heading and amount do not fit into the 140
// characters of a SEPA message, so the heading must be complete. A longer
// message could add a movement; then refuse mails with more than one.
var skCSOBInfo24 = layout{
	heading: regexp.MustCompile(`(?m)\A(?:dovoľujeme si Vám oznámiť, že )?` +
		`dňa ([\d.]+) bola na účte (SK\d{2}(?: \d{4}){5})(?: .+)? zaúčtovaná suma SEPA platobného príkazu:$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = compact(head[2])

		return m.date(head[1], "2.1.2006")
	},
	many: true,
	labels: []label{
		{"suma", value, (*movement).amount},
		{"z účtu", value, (*movement).otherAccount},
		{"banka", value, (*movement).otherBank},
		{"názov protiúčtu", payer, (*movement).otherName},
		{"referencia platiteľa", payer, (*movement).reference},
		{"informácia pre príjemcu", payer, (*movement).message},
		{"Zostatok na účte po zaúčtovaní sumy platobnej operácie", value, (*movement).balance},
		{"Ďakujeme za využitie služieb ČSOB Info 24", end, nil},
	},
}
