package bmail

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// movement is a transaction while its notice is being read. Its methods read
// one printed value each and are what the labels of a layout point to.
type movement struct {
	Transaction

	zone      *time.Location
	direction string // "+" or "-" when the words of the bank tell it
}

// amount reads the sum of the movement. Its sign is the printed one or the
// direction from the words of the bank; without either, or when the two
// disagree, the notice is broken.
func (m *movement) amount(text string) error {
	sum, err := parseMoney(text)
	if err != nil {
		return err
	}

	switch {
	case sum.sign == "" && m.direction == "":
		return errors.New("nothing says whether it is a credit or a debit")
	case sum.sign != "" && m.direction != "" && sum.sign != m.direction:
		return fmt.Errorf("%q does not fit the words of the bank", text)
	case sum.sign == "":
		sum.sign = m.direction
	}

	m.Amount, m.Currency = sum.signed(), sum.currency

	return nil
}

// amountAgain reads the sum that the heading has stated already.
func (m *movement) amountAgain(text string) error {
	amount, currency := m.Amount, m.Currency

	err := m.amount(text)
	if err == nil && (m.Amount != amount || m.Currency != currency) {
		err = fmt.Errorf("%q is not the sum of the heading", text)
	}

	return err
}

// errTwice is about a line that the bank prints once, so the other side wrote one
// of the two.
var errTwice = errors.New("printed twice, one of them can be forged")

// original reads the sum before conversion. finish gives it the sign of amount.
func (m *movement) original(text string) error {
	sum, err := parseMoney(text)
	m.OriginalAmount, m.OriginalCurrency = sum.value, sum.currency

	return err
}

// balance and available read what is left on the account. The label must be
// listed below the amount: a sum in another currency than the movement is left
// out, since one currency covers them all.
func (m *movement) balance(text string) error {
	return m.left(&m.Balance, text)
}

func (m *movement) available(text string) error {
	return m.left(&m.AvailableBalance, text)
}

func (m *movement) left(field *Decimal, text string) error {
	sum, err := parseMoney(text)
	if err == nil && sum.currency == m.Currency {
		*field = sum.signed()
	}

	return err
}

// date reads the day, or the moment in the zone of the bank, in the first of
// the time layouts that fits. "2.1.2006" also reads "07.12.2026" and "7. 12. 2026".
func (m *movement) date(text string, layouts ...string) error {
	text = strings.ReplaceAll(strings.TrimSpace(text), ". ", ".")

	for _, layout := range layouts {
		moment, err := time.ParseInLocation(layout, text, m.zone)
		if err != nil {
			continue
		}

		if moment.Year() < 2000 && !strings.Contains(layout, "2006") {
			moment = moment.AddDate(100, 0, 0) // Go reads the short years 69 to 99 as 19xx
		}

		m.Date = Date{Time: moment, DayOnly: !strings.Contains(layout, ":04")}

		return nil
	}

	return fmt.Errorf("%q is no date", text)
}

// clock adds the time that the bank prints apart from the day. Without a day it
// says nothing.
func (m *movement) clock(text, layout string) error {
	if m.Date.IsZero() {
		return nil
	}

	return m.date(m.Date.Format(time.DateOnly)+" "+text, time.DateOnly+" "+layout)
}

// account reads the own account. A second line can only complete the first one,
// such as ČSOB's number with the code of the bank: any other account comes from
// the other side.
func (m *movement) account(text string) error {
	return stateAccount(&m.Account, compact(text))
}

func (m *movement) card(text string) error {
	m.Card = compact(text)
	return nil
}

// otherAccount reads the account of the other side. ČSOB prints an empty one
// as "/".
func (m *movement) otherAccount(text string) error {
	return stateAccount(&m.CounterpartyAccount, strings.TrimPrefix(compact(text), "/"))
}

// bankCode completes a number that the bank has printed without it.
var bankCode = regexp.MustCompile(`^([\d-]+)/\d{4}$`)

func stateAccount(field *string, account string) error {
	if *field != "" && account != *field && bankCode.ReplaceAllString(account, "$1") != *field {
		return fmt.Errorf("%q does not fit the account %q above it", account, *field)
	}

	*field = account

	return nil
}

func (m *movement) otherName(text string) error {
	if m.CounterpartyName != "" && text != m.CounterpartyName {
		return fmt.Errorf("%q does not fit the name %q above it", text, m.CounterpartyName)
	}

	m.CounterpartyName = text

	return nil
}

func (m *movement) otherBank(text string) error {
	m.CounterpartyBank = text
	return nil
}

func (m *movement) vs(text string) (err error) {
	m.VS, err = parseSymbol(text)
	return err
}

func (m *movement) ss(text string) (err error) {
	m.SS, err = parseSymbol(text)
	return err
}

func (m *movement) ks(text string) (err error) {
	m.KS, err = parseSymbol(text)
	return err
}

// reference reads the payer's reference and the symbols in it. The fields of
// the bank win over them.
func (m *movement) reference(text string) error {
	m.Reference = text

	vs, ss, ks := Symbols(text)
	m.VS = cmp.Or(m.VS, vs)
	m.SS = cmp.Or(m.SS, ss)
	m.KS = cmp.Or(m.KS, ks)

	return nil
}

func (m *movement) message(text string) error {
	m.Message = text
	return nil
}

func (m *movement) description(text string) error {
	m.Description = text
	return nil
}

func (m *movement) bankReference(text string) error {
	m.BankReference = text
	return nil
}

// finish checks what every notice with a sum must have.
func (m *movement) finish() error {
	if m.Status == "" {
		return errors.New("no status")
	}

	if m.Amount == "" {
		return errors.New("no amount")
	}

	if m.OriginalCurrency == m.Currency {
		m.OriginalAmount, m.OriginalCurrency = "", ""
	}

	if m.OriginalAmount != "" && strings.HasPrefix(string(m.Amount), "-") {
		m.OriginalAmount = "-" + m.OriginalAmount
	}

	return nil
}

// money is a printed sum.
type money struct {
	sign     string // "+", "-" or empty when none is printed
	value    Decimal
	currency string // ISO 4217, empty when none is printed
}

func (s money) signed() Decimal {
	if s.sign == "-" {
		return "-" + s.value
	}

	return s.value
}

var (
	moneyPattern = regexp.MustCompile(
		`^([+-]?) ?([A-Z]{3}|Kč|€|zł|円)? ?([+-]?)([1-9]\d{0,2}(?:[ ,.']\d{3})+|\d+)(?:([.,])(\d{1,2}))? ?([A-Z]{3}|Kč|€|zł|円)?\.?$`)

	currencySigns = map[string]string{"Kč": "CZK", "€": "EUR", "zł": "PLN", "円": "JPY"}

	// ISO 4217 without the two decimals that every other currency has.
	noDecimals    = " BIF CLP DJF GNF ISK JPY KMF KRW PYG RWF UGX UYI VND VUV XAF XOF XPF "
	threeDecimals = " BHD IQD JOD KWD LYD OMR TND "
)

// parseMoney reads a sum such as "1 243,29 EUR", "-1.234,56", "CZK 1,234.75" or
// "20,000": one or two digits behind the last separator are decimals, three are
// thousands. The full stop of a sentence may follow. "$" is a different currency
// in each bank, so the bank replaces it first.
func parseMoney(text string) (money, error) {
	refused := fmt.Errorf("%q is no amount", text)

	parts := moneyPattern.FindStringSubmatch(strings.ReplaceAll(text, "\u2212", "-"))
	if len(parts) == 0 || parts[1] != "" && parts[3] != "" || parts[2] != "" && parts[7] != "" {
		return money{}, refused
	}

	currency := parts[2] + parts[7]
	if code, ok := currencySigns[currency]; ok {
		currency = code
	}

	// One separator for thousands and another one for decimals: "1.234.56" has
	// lost a digit or is no amount.
	whole, thousands := parts[4], ""

	if separator := strings.IndexAny(whole, " ,.'"); separator >= 0 {
		thousands = whole[separator : separator+1]
		whole = strings.ReplaceAll(whole, thousands, "")
	}

	if !digits.MatchString(whole) || thousands != "" && thousands == parts[5] {
		return money{}, refused
	}

	whole = cmp.Or(strings.TrimLeft(whole, "0"), "0")
	decimals := (parts[6] + "00")[:2]

	switch {
	case currency != "" && strings.Contains(threeDecimals, currency):
		return money{}, refused // three digits would be read as thousands
	case currency == "" || !strings.Contains(noDecimals, currency):
		whole += "." + decimals
	case decimals != "00":
		return money{}, refused
	}

	if _, err := Decimal(whole).Minor(); err != nil {
		return money{}, refused // more digits than money has
	}

	return money{sign: parts[1] + parts[3], value: Decimal(whole), currency: currency}, nil
}

var (
	digits = regexp.MustCompile(`^\d+$`)

	// A symbol in "/VS1/SS2/KS3" or in "VS: 1 SS: 2".
	symbolPattern = regexp.MustCompile(
		`(?i)(?:/([VK]S|[SŠ]S)|(?:^|[^\pL\pN/])([VK]S|[SŠ]S) ?: ?)(\d+)(?:$|[^\pL\pN])`)
)

// parseSymbol reads a symbol from its own field. The digits stay as printed,
// only zeros mean that there is none.
func parseSymbol(text string) (string, error) {
	if !digits.MatchString(text) {
		return "", fmt.Errorf("%q is no symbol", text)
	}

	if strings.Trim(text, "0") == "" {
		return "", nil
	}

	return text, nil
}

// Symbols reads the variable, specific and constant symbol from a payer's text:
// "/VS1/SS2/KS3" in any order, or "VS: 1". The first of each counts. Parse uses
// it for Reference; for Message it is up to the caller, since anyone can write
// anything there.
func Symbols(text string) (vs, ss, ks string) {
	for text != "" {
		place := symbolPattern.FindStringSubmatchIndex(text)
		if place == nil {
			break
		}

		name := text[max(place[2], place[4]):max(place[3], place[5])]
		symbol, _ := parseSymbol(text[place[6]:place[7]]) // the pattern has digits only

		switch strings.ToUpper(name) {
		case "VS":
			vs = cmp.Or(vs, symbol)
		case "KS":
			ks = cmp.Or(ks, symbol)
		default:
			ss = cmp.Or(ss, symbol)
		}

		text = text[place[7]:] // the character behind the digits can open the next symbol
	}

	return vs, ss, ks
}

var gluedAccount = regexp.MustCompile(`^(?:[A-Z]{2}\d{2}[A-Z0-9]{11,30}\b|\d{4}/\d{6,7}-\d{10}|(?:\d{1,6}-)?\d{2,10}/\d{4})`)

// cutAccount separates an account from what stands behind it, usually the name
// of its holder: "1000000005/5500Firma s.r.o.", "SK77... Vzorova Jana".
func cutAccount(text string) (account, rest string, err error) {
	account = gluedAccount.FindString(text)
	if account == "" {
		return "", "", fmt.Errorf("%q starts with no account", text)
	}

	return account, strings.TrimSpace(text[len(account):]), nil
}

func compact(text string) string {
	return strings.ReplaceAll(text, " ", "")
}
