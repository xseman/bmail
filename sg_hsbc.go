package bmail

import (
	"regexp"
	"time"
)

// HSBC in Singapore sends its alerts from Hong Kong.
var sgHSBC = bank{
	id:      "sg-hsbc",
	domains: []string{"notification.hsbc.com.hk"},
	zone:    mustZone("Asia/Singapore"),
	formats: []format{
		{
			name:  "card",
			mark:  regexp.MustCompile(`Please note there was a transaction made on your HSBC credit card\.`),
			parse: sgHSBCCard.read,
		},
	},
}

var sgHSBCCard = layout{
	heading: regexp.MustCompile(`\APlease note there was a transaction made on your HSBC credit card\.`),
	open: func(m *movement, _ []string) error {
		m.Status = Pending
		m.direction = "-"

		return nil
	},
	style: stacked,
	labels: []label{
		{"Card Number", value, (*movement).card},
		{"Transaction Date", value, func(m *movement, text string) error {
			return m.date(text, "02/Jan/2006")
		}},
		{"Transaction Time", value, func(m *movement, text string) error {
			return m.clock(text, time.TimeOnly)
		}},
		{"Transaction Amount", value, (*movement).amount},
		{"Description", payer, (*movement).otherName},
		{"You can also log on", end, nil},
	},
}
