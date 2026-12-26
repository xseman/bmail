package bmail

import (
	"errors"
	"regexp"
)

var sgUOB = bank{
	id:      "sg-uob",
	domains: []string{"uobgroup.com"},
	zone:    mustZone("Asia/Singapore"),
	formats: []format{
		{
			name:  "alert",
			mark:  regexp.MustCompile(`You made a (?:NETS QR payment|PayNow transfer) of `),
			parse: sgUOBPayment.read,
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`You made/scheduled a (?:funds transfer|bill payment)\(s\) of `),
			parse: sgUOBTransfer.read,
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`An ATM cash withdrawal of `),
			parse: sgUOBCash.read,
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`(?:A|The 1st) transaction of [A-Z]{3} \S+ was made with your UOB Card `),
			parse: sgUOBCard.read,
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`A transaction of \S+ [A-Z]{3} made with your UOB card `),
			parse: sgUOBReversal.read,
		},
	},
}

// The other side can write a whole ending of the sentence into its name, so the
// name goes on to the last one.
const (
	sgUOBOther   = `((?s:.+))`
	sgUOBSum     = `([A-Z]{3} [\d,.]+)`
	sgUOBMoment  = ` at (\d+:\d\d[AP]M SGT, \d+ \w{3} \d\d)\.`
	sgUOBPrinted = "3:04PM SGT, 2 Jan 06"
)

var sgUOBPayment = layout{
	heading: regexp.MustCompile(`\AYou made a (?:(NETS QR payment) of ` + sgUOBSum + ` to ` + sgUOBOther + `|` +
		`(PayNow transfer) of ` + sgUOBSum + ` to ` + sgUOBOther + ` \((?:UEN|Mobile) ending \w+\)) on your a/c ending (\d{4})` + sgUOBMoment),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.Description = head[1] + head[4]
		m.CounterpartyName = head[3] + head[6]
		m.Account = head[7]

		return errors.Join(m.amount(head[2]+head[5]), m.date(head[8], sgUOBPrinted))
	},
}

var sgUOBTransfer = layout{
	heading: regexp.MustCompile(`\AYou made/scheduled a (?:` +
		`(funds transfer\(s\)) of ` + sgUOBSum + ` to ` + sgUOBOther + ` a/c ending (\d{4}) from|` +
		`(bill payment\(s\)) of ` + sgUOBSum + ` to ` + sgUOBOther + ` on) your a/c ending (\d{4})` + sgUOBMoment),
	open: func(m *movement, head []string) error {
		m.Status = Pending // "scheduled": the money can still be on the account
		m.direction = "-"
		m.Description = head[1] + head[5]
		m.CounterpartyBank = head[3]
		m.CounterpartyAccount = head[4]
		m.CounterpartyName = head[7]
		m.Account = head[8]

		return errors.Join(m.amount(head[2]+head[6]), m.date(head[9], sgUOBPrinted))
	},
}

var sgUOBCash = layout{
	heading: regexp.MustCompile(`\AAn (ATM cash withdrawal) of ` + sgUOBSum +
		` was made on your UOB account ending with (\d{4}) at (\d+:\d\d[AP]M \d+ \w{3} \d\d), SGT\.`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.Description = head[1]
		m.Account = head[3]

		return errors.Join(m.amount(head[2]), m.date(head[4], "3:04PM 2 Jan 06"))
	},
}

var sgUOBCard = layout{
	heading: regexp.MustCompile(`\A(?:A|The 1st) transaction of ` + sgUOBSum +
		` was made with your UOB Card ending (\d{4}) on (\d\d/\d\d/\d\d) at ` + sgUOBOther + `\. If unauthorised, call `),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.Card = head[2]
		m.CounterpartyName = head[4]

		return errors.Join(m.amount(head[1]), m.date(head[3], "02/01/06"))
	},
}

var sgUOBReversal = layout{
	heading: regexp.MustCompile(`\AA transaction of ([\d,.]+ [A-Z]{3}) made with your UOB card ending (\d{4})` +
		` on (\d+ \w{3} \d\d, \d+:\d\d[AP]M) at ` + sgUOBOther + ` has been (reversed)\.`),
	open: func(m *movement, head []string) error {
		m.Status = Pending // the hold is released, nothing says that the sum was booked before
		m.direction = "+"
		m.Card = head[2]
		m.CounterpartyName = head[4]
		m.Description = head[5]

		return errors.Join(m.amount(head[1]), m.date(head[3], "2 Jan 06, 3:04PM"))
	},
}
