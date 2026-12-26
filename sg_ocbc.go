package bmail

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var sgOCBC = bank{
	id:      "sg-ocbc",
	domains: []string{"ocbc.com"},
	zone:    mustZone("Asia/Singapore"),
	formats: []format{
		{
			name:  "card",
			mark:  regexp.MustCompile(`We wish to inform you that [A-Z]{3}\S+ was charged `),
			parse: sgOCBCCard.once(sgOCBCGreetingLine),
		},
		{
			name: "account",
			mark: regexp.MustCompile(`The following (?:PayNow transfer|NETS QR payment) has been made|` +
				`As you requested, we have sent money to `),
			parse: sgOCBCPayment.once(sgOCBCGreetingLine, sgOCBCUsing),
		},
		{
			name: "account",
			mark: regexp.MustCompile(`We have received your request to make the following transfer:|` +
				`As you instructed, we have deposited your contribution in your SRS Account:`),
			parse: sgOCBCTransfer.once(sgOCBCGreetingLine),
		},
		{
			name:  "account",
			mark:  regexp.MustCompile(`A deposit was made in your account\.`),
			parse: sgOCBCDeposit.once(sgOCBCGreetingLine),
		},
		{
			name:  "account",
			mark:  regexp.MustCompile(`A sum of [A-Z]{3} \S+ was withdrawn from your account `),
			parse: sgOCBCWithdrawal.once(sgOCBCGreetingLine),
		},
	},
}

// sgOCBCGreeting stands right above the sentence of every movement. A sentence can
// name the other side above any sum, and the name could go on with a sentence of
// another kind.
const sgOCBCGreeting = `Dear Valued Customer\n+`

var (
	sgOCBCGreetingLine = regexp.MustCompile(sgOCBCGreeting)

	// sgOCBCUsing ends the name in the sentence.
	sgOCBCUsing = regexp.MustCompile(
		` using (?:(?:his/her|their) (?:Mobile|NRIC|Unique Entity Number \(UEN\))|Virtual Payment Address UEN number) `)
)

var sgOCBCCard = layout{
	heading: regexp.MustCompile(`(?m)\A` + sgOCBCGreeting +
		`We wish to inform you that ([A-Z]{3}[\d,.]+) was charged at (\d\d:\d\d on \d\d-\w{3}-\d\d)` +
		` to your card\s\(-(\d{4})\) at (.+)\.$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.Card = head[3]
		m.CounterpartyName = head[4]

		return errors.Join(m.amount(head[1]), m.date(head[2], "15:04 on 02-Jan-06"))
	},
}

// sgOCBCPayment names the other side and prints no account of it.
var sgOCBCPayment = layout{
	heading: regexp.MustCompile(`(?m)\A` + sgOCBCGreeting + `(?:` +
		`The following (PayNow transfer) has been made to ((?s:.+)) using (?:his/her|their) ` +
		`(?:Mobile|NRIC|Unique Entity Number \(UEN\)) \S+$|` +
		`The following (NETS QR payment) has been made:$|` +
		`As you requested, we have sent money to ((?s:.+)) using Virtual Payment Address UEN number \S+ ` +
		`Here are the details of your transfer:$)`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.Description = head[1] + head[3]
		m.CounterpartyName = head[2] + head[4]

		return nil
	},
	labels: []label{
		{"Date|Date of Transfer", value, sgOCBCDate},
		{"Time|Time of Transfer", value, sgOCBCTime},
		{"Amount", value, (*movement).amount},
		{"From your account", value, sgOCBCOwn},
		{"To", payer, (*movement).otherName},
		{"NETS merchant ID", value, nil},
		{"NETS Stan ID", value, nil},
		{"Description", value, (*movement).message},
		{"Description/reference no.", value, (*movement).reference},
		{"Reference number", value, (*movement).bankReference},
		{"If you have any questions", end, nil},
		{"For assistance at any time", end, nil},
	},
}

var sgOCBCTransfer = layout{
	heading: regexp.MustCompile(`(?m)\A` + sgOCBCGreeting + `(?:` +
		`We have received your (request) to make the following transfer:$|` +
		`As you instructed, we have deposited your (contribution) in your SRS Account:$)`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		if head[1] != "" {
			m.Status = Pending // the bank has only accepted the order
		}

		m.direction = "-"
		m.Description = head[1] + head[2]

		return nil
	},
	labels: []label{
		{"Date of Transfer|SRS Contribution Date", value, sgOCBCDate},
		{"Time of Transfer", value, sgOCBCTime},
		{"Amount", value, (*movement).amount},
		{"From your account|From Account", value, sgOCBCOwn},
		{"To account", payer, sgOCBCOther},
		{"Reference number", value, (*movement).bankReference},
		{"Status", value, nil},
		{"If you have any questions", end, nil},
		{"For assistance at any time", end, nil},
	},
}

var sgOCBCDeposit = layout{
	heading: regexp.MustCompile(`\A` + sgOCBCGreeting + `A (deposit) was made in your account\. Here are the details:`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "+"
		m.Description = head[1]

		return nil
	},
	labels: []label{
		{"Date of deposit", value, sgOCBCDate},
		{"Time of deposit", value, sgOCBCTime},
		{"Amount", value, (*movement).amount},
		{"Account that money was deposited in", value, sgOCBCOwn},
		{"Reference", payer, (*movement).reference},
		{"Mode of transfer", value, (*movement).description},
		{"If you have any questions", end, nil},
		{"For assistance at any time", end, nil},
	},
}

var sgOCBCWithdrawal = layout{
	heading: regexp.MustCompile(`\A` + sgOCBCGreeting +
		`A sum of ([A-Z]{3} [\d,.]+) was (withdrawn) from your account \(-(\d+)\)` +
		` at (\d+:\d\d [AP]M on \d+ \w{3} \d{4})\.`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.Description = head[2]
		m.Account = head[3]

		return errors.Join(m.amount(head[1]), m.date(head[4], "3:04 PM on 2 Jan 2006"))
	},
}

func sgOCBCDate(m *movement, text string) error {
	return m.date(text, "02 Jan 2006", "02/01/2006")
}

// sgOCBCTime reads "08:02 AM", "12:08pm", "12.00 PM" and "14:52 PM", with or
// without the zone behind it.
func sgOCBCTime(m *movement, text string) error {
	clock := strings.TrimSpace(strings.TrimSuffix(text, "SGT"))
	clock = strings.ToUpper(strings.NewReplacer(".", ":", " ", "").Replace(clock))

	return m.clock(clock, "15:04PM")
}

// An account is "360 Account (-123456)", "Name (-999999) at BANK" or "XXXXXXXX3456".
var sgOCBCAccount = regexp.MustCompile(`(?s)^(?:(?:(.*) )?\(-(\d+)\)(?: at (.+))?|(X+\d+))$`)

func sgOCBCOwn(m *movement, text string) error {
	parts := sgOCBCAccount.FindStringSubmatch(text)
	if parts == nil {
		return fmt.Errorf("%q is no account", text)
	}

	return m.account(parts[2] + parts[4])
}

func sgOCBCOther(m *movement, text string) error {
	parts := sgOCBCAccount.FindStringSubmatch(text)
	if parts == nil {
		return fmt.Errorf("%q is no account", text)
	}

	m.CounterpartyName = parts[1]
	m.CounterpartyBank = parts[3]

	return m.otherAccount(parts[2] + parts[4])
}
