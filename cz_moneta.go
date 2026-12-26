package bmail

import "regexp"

var czMoneta = bank{
	id:      "cz-moneta",
	domains: []string{"moneta.cz"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{name: "notice", mark: regexp.MustCompile(`(?m)^(?:Přišly|Odešly) peníze\n+Účet:`), parse: czMonetaNotice.read},
	},
}

var czMonetaNotice = layout{
	heading: regexp.MustCompile(`(?m)\A(Přišly|Odešly) peníze$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = map[string]string{"Přišly": "+", "Odešly": "-"}[head[1]]

		return nil
	},
	style: stacked,
	labels: []label{
		{"Účet", value, (*movement).account},
		{"Datum", value, func(m *movement, text string) error { return m.date(text, "2.1.2006") }},
		{"Částka", value, (*movement).amount},
		{"Popis", payer, czMonetaDescription},
		{"Od", value, (*movement).otherAccount},
		{"Disponibilní zůstatek", value, (*movement).available},
		{"Účetní zůstatek", value, (*movement).balance},
	},
}

// czMonetaVS is greedy to find the last one: the bank prints its own behind the
// text of the payer.
var czMonetaVS = regexp.MustCompile(`(?s)^(?:.*[^\pL\pN])?VS: ?(\d+)\b`)

func czMonetaDescription(m *movement, text string) error {
	m.Description = text

	if symbol := czMonetaVS.FindStringSubmatch(text); symbol != nil {
		return m.vs(symbol[1])
	}

	return nil
}
