package bmail

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var sgDBS = bank{
	id:      "sg-dbs",
	domains: []string{"dbs.com"},
	zone:    mustZone("Asia/Singapore"),
	formats: []format{
		{
			name: "alert",
			mark: regexp.MustCompile(sgDBSReference + `(?:` +
				`We refer to (?:your|a) .+ dated .+ that the transaction was completed\.|` +
				`Your .+ dated .+ has been completed\.|` +
				`You['’]ve successfully made a |` +
				`Your NETS Scan & Pay transaction )`),
			parse: sgDBSOutgoing.read,
		},
		{
			name: "alert",
			mark: regexp.MustCompile(sgDBSReference + `(?:` +
				`You have received [A-Z]{3} \S+ (?:via|on) |` +
				`We refer to your PayLah! refund transaction )`),
			parse: sgDBSIncoming.read,
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(sgDBSReference + `Your GIRO deduction is successful\.`),
			parse: sgDBSGiro.read,
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`A cash amount of [A-Z]{3}\S+ was withdrawn `),
			parse: sgDBSCash.read,
		},
	},
}

// The reference stands above the sentence of the movement, some mails have none.
const (
	sgDBSReference = `(?:Transaction Ref: ?(.+)\n+(?:Dear .+\n+)?)?`
	sgDBSSum       = `([A-Z]{3} ?[\d,.]+)`
	sgDBSEnd       = "If unauthorised|If unauthorized|To view your transactions|Didn't expect these funds|Didn’t expect these funds"
)

// The value stands behind the label or below it, by the kind of the mail. A name
// with a colon is the first case.
//
// The day has a year only in the sentence of a card payment. Elsewhere the date
// is left out.
var sgDBSOutgoing = layout{
	heading: regexp.MustCompile(`\A` + sgDBSReference + `(?:` +
		`We refer to (?:your (card transaction) request dated (\d\d/\d\d/\d\d)|(?:your|a) (` +
		`PAYNOW|PayNow(?: Transfer)?|FAST Interbank Funds Transfer|Funds Transfer to own account|Bill Payment|` +
		`PayLah! (?:Transfer|Scan & Pay Transfer|Google Pay UEN))(?: transaction)? dated \d\d \w{3})\. ` +
		`We are pleased to confirm that the transaction was completed\.|` +
		`Your (Funds Transfer to Other DBS/POSB account) dated \d\d \w{3} has been completed\.|` +
		`You['’]ve successfully made a (bill payment|payment for your other bank['’]s credit card)\.|` +
		`Your (NETS Scan & Pay) transaction on .+ was successful\.)`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.BankReference = head[1]
		m.Description = head[2] + head[4] + head[5] + head[6] + head[7]

		if head[3] == "" {
			return nil
		}

		m.Status = Pending // a payment with a card

		return m.date(head[3], "02/01/06")
	},
	style: stacked,
	labels: []label{
		{"Date & Time|Date and Time|Date & Time:|Date and Time:", value, sgDBSTime},
		{"Amount|Amount:", value, sgDBSAmount},
		{"From|From:", value, sgDBSOwn},
		{"To|To:", payer, sgDBSOther},
		{sgDBSEnd, end, nil},
	},
}

var sgDBSIncoming = layout{
	heading: regexp.MustCompile(`\A` + sgDBSReference + `(?:` +
		`You have received ` + sgDBSSum + ` via (PayNow|FAST transfer) on (\d\d \w{3} \d{4} \d\d:\d\d) +SGT\.|` +
		`You have received ` + sgDBSSum + ` on \d\d \w{3} \d\d:\d\d \(SGT\) from ((?s:.+)) to your account via (PayNow)\.|` +
		`We refer to your (PayLah! refund) transaction below and are pleased to confirm that the transaction was completed\.)`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "+"
		m.BankReference = head[1]
		m.Description = head[3] + head[7] + head[8]
		m.CounterpartyName = head[6]

		if head[8] != "" {
			return nil // the sum has its own line
		}

		err := m.amount(head[2] + head[5])
		if head[4] != "" {
			err = errors.Join(err, m.date(head[4], "02 Jan 2006 15:04"))
		}

		return err
	},
	style: stacked,
	labels: []label{
		{"Date & Time|Date & Time:", value, sgDBSTime},
		{"Amount|Amount:", value, sgDBSAmount},
		{"From|From:", payer, (*movement).otherName},
		{"To|To:", value, sgDBSOwn},
		{sgDBSEnd, end, nil},
	},
}

var sgDBSGiro = layout{
	heading: regexp.MustCompile(`\A` + sgDBSReference + `Your (GIRO deduction) is successful\.`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.BankReference = head[1]
		m.Description = head[2]

		return nil
	},
	style: stacked,
	labels: []label{
		{"Date and Time|Date and Time:", value, sgDBSTime},
		{"From|From:", value, sgDBSOwn},
		{"Paying to|Paying to:", payer, (*movement).otherName},
		{"Payment amount|Payment amount:", value, sgDBSAmount},
		{"Bill Reference number|Bill Reference number:", value, (*movement).reference},
		{sgDBSEnd, end, nil},
	},
}

var sgDBSCash = layout{
	heading: regexp.MustCompile(`\AA (cash) amount of ` + sgDBSSum +
		` was withdrawn using your DBS/POSB card ending (\d{4}) on \d\d \w{3} at \d\d:\d\d\.`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.Description = head[1]
		m.Card = head[3]

		return m.amount(head[2])
	},
}

func sgDBSAmount(m *movement, text string) error {
	return m.amount(strings.Replace(text, "S$", "SGD", 1))
}

// sgDBSTime completes the day of the sentence, the line itself has no year.
func sgDBSTime(m *movement, text string) error {
	day := m.Date
	if day.IsZero() || !day.DayOnly {
		return nil
	}

	err := m.date(day.Format("2006 ")+text, "2006 02 Jan 15:04 (SGT)")
	if err == nil && m.Date.YearDay() != day.YearDay() {
		err = fmt.Errorf("%q is not the day of the sentence", text)
	}

	return err
}

var (
	sgDBSOwnPattern   = regexp.MustCompile(`(card|A/C|[Aa]ccount) ending +(\d{4})\)?$`)
	sgDBSOtherPattern = regexp.MustCompile(`(?s)^(.+)\s\(?(?i:(A/C)|Mobile|Mobile no\.|UEN|Ref) ending +(\w+)\)?$`)
)

func sgDBSOwn(m *movement, text string) error {
	if strings.HasPrefix(text, "PayLah! Wallet (Mobile ending ") {
		return nil // a phone number is no account
	}

	parts := sgDBSOwnPattern.FindStringSubmatch(text)

	switch {
	case parts == nil:
		return fmt.Errorf("%q is no account", text)
	case parts[1] == "card":
		return m.card(parts[2])
	}

	return m.account(parts[2])
}

// sgDBSOther reads "Test Person (A/C ending 4444)". The bank prints an account
// only for a transfer of funds, elsewhere it is a part of the name.
func sgDBSOther(m *movement, text string) error {
	m.CounterpartyName = text

	if parts := sgDBSOtherPattern.FindStringSubmatch(text); parts != nil {
		m.CounterpartyName = parts[1]

		if parts[2] != "" && strings.Contains(m.Description, "Funds Transfer") {
			m.CounterpartyAccount = parts[3]
		}
	}

	return nil
}
