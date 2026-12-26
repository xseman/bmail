package bmail

import (
	"errors"
	"regexp"
	"strings"
)

var sgTrust = bank{
	id:      "sg-trust",
	domains: []string{"trustbank.sg"},
	zone:    mustZone("Asia/Singapore"),
	formats: []format{
		{name: "alert", mark: regexp.MustCompile(`You've spent [A-Z]{3} \S+ (?:at|using) `), parse: sgTrustCard.read},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`We've (?:cancelled your purchase of|refunded [A-Z]{3}|partially reversed your purchase at) `),
			parse: sgTrustReleased.read,
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`You(?:'ve received a PayNow transfer of| have received [A-Z]{3} \S+ from) `),
			parse: sgTrustIncoming.read,
		},
		{
			name:  "alert",
			mark:  regexp.MustCompile(`Your (?:PayNow transfer|Own Account Transfer|transaction) of (?:[A-Z]{3}|S\$) `),
			parse: sgTrustOutgoing.read,
		},
		{name: "alert", mark: regexp.MustCompile(`A local transfer of `), parse: sgTrustLocal.read},
	},
}

// The sentence of the movement can follow others on the same line. The text of
// the other side can hold a whole sentence, so it goes on to the last place that
// ends as the bank does.
const (
	sgTrustStart = `\A(?:.*? )?`
	sgTrustSum   = `((?:[A-Z]{3}|S\$) [\d,.]+)`
	sgTrustTime  = ` on (\d+ \w{3} \d{4} \d+:\d+) ?(?:SGT|GMT\+08:00)`
	sgTrustName  = `Trust [\w ]*card`
	sgTrustOther = `((?s:.+))`
)

var sgTrustCard = layout{
	heading: regexp.MustCompile(sgTrustStart + `You've spent ` + sgTrustSum + ` (?:` +
		`using ` + sgTrustName + ` at ` + sgTrustOther + sgTrustTime + `|` +
		`at ` + sgTrustOther + `(?:` + sgTrustTime + ` with ` + sgTrustName + `| with ` + sgTrustName + sgTrustTime + `))\.`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.CounterpartyName = head[2] + head[4]

		return sgTrustRead(m, head[1], head[3]+head[5]+head[6])
	},
}

// The mail says that the money is released, not that the bank has booked it.
var sgTrustReleased = layout{
	heading: regexp.MustCompile(sgTrustStart + `We've (?:` +
		`(cancelled) your purchase of ` + sgTrustSum + ` at ` + sgTrustOther + sgTrustTime + ` with ` + sgTrustName + `|` +
		`(refunded) ` + sgTrustSum + ` from ` + sgTrustOther + ` to your ` + sgTrustName + sgTrustTime + `|` +
		`(partially reversed) your purchase at ` + sgTrustOther + sgTrustTime + `\. ` +
		sgTrustSum + ` is released to your ` + sgTrustName + `)\.`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "+"
		m.Description = head[1] + head[5] + head[9]
		m.CounterpartyName = head[3] + head[7] + head[10]

		return sgTrustRead(m, head[2]+head[6]+head[12], head[4]+head[8]+head[11])
	},
}

var sgTrustIncoming = layout{
	heading: regexp.MustCompile(sgTrustStart + `You(?:` +
		`'ve received a (PayNow transfer) of ` + sgTrustSum + ` from ` + sgTrustOther + `|` +
		` have received ` + sgTrustSum + ` from ` + sgTrustOther + ` A/C ending (\d{4}))` + sgTrustTime + `\.`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "+"
		m.Description = head[1]
		m.CounterpartyName = head[3]
		m.CounterpartyBank = head[5]
		m.CounterpartyAccount = head[6]

		return sgTrustRead(m, head[2]+head[4], head[7])
	},
}

var sgTrustOutgoing = layout{
	heading: regexp.MustCompile(sgTrustStart + `Your (PayNow transfer|Own Account Transfer|transaction) of ` + sgTrustSum +
		` from A/C ending (\d{4}) to ` + sgTrustOther + sgTrustTime + ` is successful\.`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.Description = head[1]
		m.Account = head[3]
		m.CounterpartyName = head[4]

		return sgTrustRead(m, head[2], head[5])
	},
}

var sgTrustLocal = layout{
	heading: regexp.MustCompile(sgTrustStart + `A (local transfer) of ` + sgTrustSum +
		` from A/C ending (\d{4}) to ` + sgTrustOther + ` A/C ending (\d{4})` + sgTrustTime + ` is successful\.`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.Description = head[1]
		m.Account = head[3]
		m.CounterpartyBank = head[4]
		m.CounterpartyAccount = head[5]

		return sgTrustRead(m, head[2], head[6])
	},
}

func sgTrustRead(m *movement, sum, moment string) error {
	return errors.Join(
		m.amount(strings.Replace(sum, "S$", "SGD", 1)),
		m.date(moment, "2 Jan 2006 15:04"),
	)
}
