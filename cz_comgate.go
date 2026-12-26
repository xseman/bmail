package bmail

import (
	"fmt"
	"regexp"
)

// czComgate is a gateway. It pays the merchant later in one transfer, so none of
// its mails means booked money.
var czComgate = bank{
	id:      "cz-comgate",
	domains: []string{"comgate.cz"},
	zone:    mustZone("Europe/Prague"),
	formats: []format{
		{
			name:  "payment",
			mark:  regexp.MustCompile(`(?m)^Klient: .+\nPlátce: .*\nČástka: `),
			parse: czComgatePayment.read,
		},
		{
			name:  "refund",
			mark:  regexp.MustCompile(`(?m)^z obchodu .+ byla zadána refundace ve výši `),
			parse: czComgateRefund.read,
		},
	},
}

var czComgatePayment = layout{
	heading: regexp.MustCompile(`(?m)\AKlient: .+\nPlátce: .*\nČástka: (.+)\n(.*)$`),
	open: func(m *movement, head []string) error {
		m.direction = "+"

		switch head[2] {
		case "Potvrzeno":
			m.Status = Pending
		case "Zrušeno":
			m.Status = Rejected
		default:
			return fmt.Errorf("the state %q is unknown", head[2])
		}

		return m.amount(head[1])
	},
	labels: []label{
		{"Částka", taken, nil},
		{"Popis", payer, (*movement).message},
		{"Datum", value, czComgateDate},
		{"ID ComGate", value, (*movement).bankReference},
		{"Variabilní symbol plátce", value, (*movement).vs},
		{"ID klienta", value, nil},
	},
}

var czComgateRefund = layout{
	heading: regexp.MustCompile(`(?m)\Az obchodu .+ byla zadána refundace ve výši (.+)$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"

		return m.amount(head[1])
	},
	labels: []label{
		{"Datum žádosti", value, czComgateDate},
		{"Comgate ID", value, (*movement).bankReference},
		{"VS platby", value, (*movement).vs},
	},
}

func czComgateDate(m *movement, text string) error {
	return m.date(text, "2.1.2006 15:04:05")
}
