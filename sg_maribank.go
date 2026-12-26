package bmail

import "regexp"

var sgMariBank = bank{
	id:      "sg-maribank",
	domains: []string{"maribank.sg"},
	zone:    mustZone("Asia/Singapore"),
	formats: []format{
		{
			name:  "card",
			mark:  regexp.MustCompile(`You have made a payment to `),
			parse: sgMariBankPurchase.read,
		},
		{
			name:  "card",
			mark:  regexp.MustCompile(`We have received a payment for your Mari Credit Card\.`),
			parse: sgMariBankRepayment.read,
		},
	},
}

// The shop can write a whole ending of the sentence into its name, so the name
// goes on to the last one. The sum is in the currency of the shop, the mail does
// not state what the bank will charge for it.
var sgMariBankPurchase = layout{
	heading: regexp.MustCompile(
		`\AYou have made a payment to ((?s:.+)) on your credit card ending (\d{4})(?: with 0% FX fees)?\.`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.CounterpartyName = head[1]
		m.Card = head[2]

		return nil
	},
	style: stacked,
	labels: []label{
		{"Transaction Time", value, func(m *movement, text string) error {
			return m.date(text, "02 Jan 2006 15:04 SGT")
		}},
		{"Amount", value, (*movement).amount},
		{"If this was an unauthorised request", end, nil},
	},
}

var sgMariBankRepayment = layout{
	heading: regexp.MustCompile(`\AWe have received a (payment for your Mari Credit Card)\.`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "+"
		m.Description = head[1]

		return nil
	},
	style: stacked,
	labels: []label{
		{"Transaction Time", value, nil}, // the day has no year
		{"Payment Amount", value, (*movement).amount},
		{"For assistance or if unauthorised", end, nil},
	},
}
