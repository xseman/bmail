package bmail

import (
	"regexp"
	"time"
)

var sgCiti = bank{
	id:      "sg-citi",
	domains: []string{"citibank.com.sg"},
	zone:    mustZone("Asia/Singapore"),
	formats: []format{
		{
			name:  "card",
			mark:  regexp.MustCompile(`We would like to inform you that there is a charge made on\s`),
			parse: sgCitiCard.read,
		},
	},
}

var sgCitiCard = layout{
	heading: regexp.MustCompile(`(?m)\AWe would like to inform you that there is a charge made on\syour Citi .+ Card:$`),
	open: func(m *movement, _ []string) error {
		m.Status = Pending
		m.direction = "-"

		return nil
	},
	labels: []label{
		{"Account number", value, (*movement).card},
		{"Transaction date", value, func(m *movement, text string) error {
			return m.date(text, "02/01/06")
		}},
		{"Transaction time", value, func(m *movement, text string) error {
			return m.clock(text, time.TimeOnly)
		}},
		{"Transaction amount", value, (*movement).amount},
		{"Transaction details", payer, (*movement).otherName},
		{"If you did not make this request|Thank you for using Citi Alerts", end, nil},
	},
}
