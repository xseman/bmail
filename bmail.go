// Package bmail reads the e-mail a bank sends about a movement on an account
// ("b-mail") and returns the transactions in one model, whatever the bank,
// language or format. The model and the rules are described in docs/spec.md.
package bmail

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // the zones of the banks must load in an empty container too
)

// Errors that tell a mail nobody can read from a broken notice, which is any
// other error of Parse. An unknown format and a broken notice are for a person
// to look at: they can be a missed payment.
var (
	ErrUnknownSender = errors.New("the sender is no known bank")
	ErrUnknownFormat = errors.New("no known format fits the text")
)

// Notice is what one mail reports. A known mail without a movement, such as a
// balance, has no transactions and no error.
type Notice struct {
	Bank         string        `json:"bank"`
	Format       string        `json:"format"`
	Transactions []Transaction `json:"transactions"`
}

// Transaction is one movement on an account. An empty field is one that the
// mail does not state.
type Transaction struct {
	Status              Status  `json:"status"`
	Amount              Decimal `json:"amount,omitempty"` // a debit is negative
	Currency            string  `json:"currency,omitempty"`
	OriginalAmount      Decimal `json:"originalAmount,omitempty"`
	OriginalCurrency    string  `json:"originalCurrency,omitempty"`
	Date                Date    `json:"date,omitzero"`
	Account             string  `json:"account,omitempty"`
	Card                string  `json:"card,omitempty"`
	CounterpartyAccount string  `json:"counterpartyAccount,omitempty"`
	CounterpartyName    string  `json:"counterpartyName,omitempty"`
	CounterpartyBank    string  `json:"counterpartyBank,omitempty"`
	VS                  string  `json:"vs,omitempty"`
	SS                  string  `json:"ss,omitempty"`
	KS                  string  `json:"ks,omitempty"`
	Reference           string  `json:"reference,omitempty"`
	Message             string  `json:"message,omitempty"`
	Description         string  `json:"description,omitempty"`
	BankReference       string  `json:"bankReference,omitempty"`
	Balance             Decimal `json:"balance,omitempty"`
	AvailableBalance    Decimal `json:"availableBalance,omitempty"`
}

// Status says how far the money got. Only Booked means that it moved.
type Status string

// The states of a movement.
const (
	Booked   Status = "booked"
	Pending  Status = "pending"
	Rejected Status = "rejected"
)

// Decimal is a sum as text, "-1243.29", with the decimals of its currency. It
// is empty when the mail states no sum.
type Decimal string

var decimalPattern = regexp.MustCompile(`^-?\d+(?:\.\d{2})?$`)

// Minor returns the sum in the smallest unit of its currency: "-1243.29" EUR is
// -124329 cents, "-5000" JPY is -5000 yen. An empty sum is an error, not zero.
func (d Decimal) Minor() (int64, error) {
	if !decimalPattern.MatchString(string(d)) {
		return 0, fmt.Errorf("%q is no amount", string(d))
	}

	return strconv.ParseInt(strings.Replace(string(d), ".", "", 1), 10, 64)
}

// Date is when the bank says the movement happened. With DayOnly the mail
// states no time, and the clock of Time means nothing.
type Date struct {
	time.Time

	DayOnly bool
}

// MarshalJSON writes RFC 3339, or the bare day when the mail states no time.
func (d Date) MarshalJSON() ([]byte, error) {
	if d.DayOnly {
		return json.Marshal(d.Format(time.DateOnly))
	}

	return json.Marshal(d.Format(time.RFC3339))
}

// UnmarshalJSON reads what MarshalJSON writes: a caller can store a notice and
// load it back.
func (d *Date) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}

	layout := time.RFC3339

	d.DayOnly = len(text) == len(time.DateOnly)
	if d.DayOnly {
		layout = time.DateOnly
	}

	moment, err := time.Parse(layout, text)
	d.Time = moment

	return err
}

// bank is one sender of notices.
type bank struct {
	id      string
	domains []string // of the address in From, a subdomain counts
	zone    *time.Location
	formats []format
}

// format is one kind of mail. The mark matches words that only this format has,
// in a text whose lines are trimmed.
type format struct {
	name  string
	mark  *regexp.Regexp
	parse func(text string, zone *time.Location) ([]Transaction, error)
}

// banks is every bank that can be recognised. One without formats has only its
// sender, so its mail ends as ErrUnknownFormat.
var banks = []bank{
	skTatrabanka,
	skCSOB,
	skSLSP,
	skTrustpay,
	skVUB,
	czAirbank,
	czCeskasporitelna,
	czComgate,
	czCreditas,
	czCSOB,
	czFio,
	czKB,
	czMbank,
	czMoneta,
	czRaiffeisenbank,
	czUnicredit,
	bgPostbank,
	caRBC,
	coBancolombia,
	deSparkasse,
	jpSMBC,
	jpSMBCCard,
	jpYucho,
	plMbank,
	plPKOBP,
	sgCiti,
	sgDBS,
	sgHSBC,
	sgMariBank,
	sgOCBC,
	sgTrust,
	sgUOB,
	thKbank,
	vnVIB,
}

// Parse reads the transactions of a notice. The domain of From picks the bank;
// an empty From means that the caller vouches for the text, and every bank is
// tried. Parse does not check that the mail is genuine, see docs/spec.md.
func Parse(m Message) (Notice, error) {
	candidates := banks

	if m.From != "" {
		sender, ok := bankOf(m.From)
		if !ok {
			return Notice{}, ErrUnknownSender
		}

		candidates = []bank{sender}
	}

	text := trimLines(normalize(m.Text))

	b, f, ok := recognise(candidates, text)
	if !ok {
		return Notice{}, ErrUnknownFormat
	}

	transactions, err := f.parse(text, b.zone)
	if err != nil {
		return Notice{}, fmt.Errorf("broken notice %s %s: %w", b.id, f.name, err)
	}

	return Notice{Bank: b.id, Format: f.name, Transactions: transactions}, nil
}

func bankOf(address string) (bank, bool) {
	domain := strings.ToLower(address[strings.LastIndex(address, "@")+1:])

	for _, b := range banks {
		for _, own := range b.domains {
			if domain == own || strings.HasSuffix(domain, "."+own) {
				return b, true
			}
		}
	}

	return bank{}, false
}

// sumOrAccount is a sum or an account number as the banks print them. A date
// such as 11.12.2026 is neither.
var sumOrAccount = regexp.MustCompile(`\d[.,]\d{2}(?:[^\d.,]|$)|\d\s?(?:[A-Z]{3}|Kč|€|zł|円)(?:\PL|$)|` +
	`\$\d|\d{6}/\d{4}\b|[A-Z]{2}\d{2}(?: ?\d{4}){3}|\bending \d{4}\b`)

// recognise finds the format whose mark stands first in the text: the bank
// speaks before the other side, whose text can imitate any mark. At the same
// place the format listed first wins.
//
// No known notice states a sum or an account above its mark. One that does is of
// a kind that nobody described, such as a new wording of the bank, and the mark
// below is the text of the other side.
func recognise(candidates []bank, text string) (b bank, f format, ok bool) {
	first := len(text)

	for _, candidate := range candidates {
		for _, known := range candidate.formats {
			place := known.mark.FindStringIndex(text)
			if len(place) > 0 && place[0] < first {
				first = place[0]
				b, f, ok = candidate, known, true
			}
		}
	}

	return b, f, ok && !sumOrAccount.MatchString(text[:first])
}

// noMovement is the parser of a known mail that reports none, such as a balance.
func noMovement(string, *time.Location) ([]Transaction, error) {
	return []Transaction{}, nil
}

// errEncrypted is what the parser of a mail returns whose movement is only in an
// encrypted attachment. The caller has the key and passes the text back.
var errEncrypted = errors.New("the payment is in the encrypted attachment, decrypt it and parse its text")

func mustZone(name string) *time.Location {
	zone, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}

	return zone
}
