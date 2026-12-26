package bmail

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// CardPay, ComfortPay and TatraPay share a line of NAME=value, so the format
// listed first wins. TatraPay has SS, CS, REF or TOUT, and its OK has no AC,
// which a successful card payment always has. ComfortPay adds the stored card;
// its refusal without TRES can be a CardPay as well, with the same movement.
var skTatrabanka = bank{
	id:      "sk-tatrabanka",
	domains: []string{"tatrabanka.sk"},
	zone:    mustZone("Europe/Bratislava"),
	formats: []format{
		{name: "bmail", mark: regexp.MustCompile(`bol zostatok Vasho uctu `), parse: skTatrabankaAccount.read},
		{name: "bmail-savings", mark: regexp.MustCompile(`bol zostatok Vasho sporenia `), parse: skTatrabankaAccount.read},
		{
			name:  "bmail-credit-card",
			mark:  regexp.MustCompile(`zostatok uveroveho ramca Vasej kreditnej karty|bol zvyseny zostatok na kartovom ucte `),
			parse: skTatrabankaCreditCard.read,
		},
		{
			name:  "bmail-credit-card-bill",
			mark:  regexp.MustCompile(`[Pp]rebehla mesacna uzavierka (?:Vasej )?kreditnej karty `),
			parse: noMovement, // what is owed for the month
		},
		{
			name: "tatrapay",
			mark: regexp.MustCompile(
				`\b(?:AMT=.*)?VS=(?:.* (?:SS|CS)=.* RES=|.* RES=TOUT|[^=]* RES=OK (?:TID|SIGN)=)|\bAMT=.* REF=.* RES=`),
			parse: skTatrabankaTransfer,
		},
		{
			name:  "comfortpay",
			mark:  regexp.MustCompile(`\b(?:AMT|VS)=.* (?:TRES=|RES=FAIL TIMESTAMP=)`),
			parse: skTatrabankaCard,
		},
		{name: "cardpay", mark: regexp.MustCompile(`\b(?:AMT|VS)=.* RES=`), parse: skTatrabankaCard},
		{name: "statement", mark: regexp.MustCompile(`(?m)^Dátum zúčtovania\|`), parse: skTatrabankaStatement},
	},
}

var skTatrabankaDirections = map[string]string{"zvyseny": "+", "znizeny": "-"}

const skTatrabankaTime = "2.1.2006 15:04"

// skTatrabankaAccount is the b-mail of an account and of a savings account,
// which has a name and no number.
var skTatrabankaAccount = layout{
	heading: regexp.MustCompile(
		`(?m)\A([\d. ]+ \d+:\d+) bol zostatok Vasho (?:uctu (\S+)|sporenia .+) (zvyseny|znizeny) o (.+)$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[2]
		m.direction = skTatrabankaDirections[head[3]]

		return errors.Join(m.date(head[1], skTatrabankaTime), m.amount(head[4]))
	},
	labels: []label{
		{"uctovny zostatok", value, (*movement).balance},
		{"disponibilny zostatok", value, (*movement).available},
		{"Popis transakcie", payer, skTatrabankaDescription},
		{"Referencia platitela", payer, (*movement).reference},
		{"Informacia pre prijemcu", payer, (*movement).message},
		{"Ucet protistrany", payer, (*movement).otherName},
		{"S pozdravom$", end, nil},
	},
}

var skTatrabankaCreditCard = layout{
	heading: regexp.MustCompile(`(?m)\Adna ([\d. ]+ \d+:\d+) +bol (zvyseny|znizeny) zostatok (?:uveroveho ramca Vasej ` +
		`kreditnej karty\s+o sumu transakcie|(na kartovom ucte) o sumu) vo vyske (.+)$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending // the text says "autorizovana", a hold
		m.direction = skTatrabankaDirections[head[2]]

		if head[3] != "" {
			m.Status = Booked // the client repaid the card
		}

		return errors.Join(m.date(head[1], skTatrabankaTime), m.amount(head[4]))
	},
	labels: []label{
		{"Cislo karty|Meno karty", value, (*movement).card},
		{"Popis transakcie", payer, (*movement).description},
		{"Disponibilny zostatok", value, (*movement).available},
		{"S pozdravom$", end, nil},
	},
}

var (
	skTatrabankaOther = regexp.MustCompile(`^(?:[A-Za-z]+ )?(\d{4}/\d{6,7}-\d{10})$`)
	skTatrabankaMask  = regexp.MustCompile(`^\d{4}\*+\d{4}\b`)
)

// skTatrabankaDescription also finds the account, "CCINT 1100/000000-2600000118",
// or the card, "4405*******1111 dom nakup aut", which is reported when the
// payment is authorised and not when it is booked.
func skTatrabankaDescription(m *movement, text string) error {
	m.Description = text

	if other := skTatrabankaOther.FindStringSubmatch(text); other != nil {
		m.CounterpartyAccount = other[1]
	}

	if card := skTatrabankaMask.FindString(text); card != "" {
		m.Card = card
		m.Status = Pending
	}

	return nil
}

// skTatrabankaCard reads CardPay and ComfortPay. OK means that the card was
// authorised, the money comes later.
func skTatrabankaCard(text string, zone *time.Location) ([]Transaction, error) {
	fields, err := skTatrabankaFields(text)
	if err != nil {
		return nil, err
	}

	m := movement{zone: zone, direction: "+"}
	m.Status = Pending

	switch fields["TXN"] {
	case "", "PA", "CPA":
	case "CB":
		m.direction = "-"
	case "SPA":
		return noMovement(text, zone) // a hold is released
	default:
		return nil, fmt.Errorf("TXN: %q is unknown", fields["TXN"])
	}

	return skTatrabankaPayment(m, fields)
}

// skTatrabankaTransfer reads TatraPay, where OK means credited. The form of
// 2009, without HMAC, says only that the order was processed.
func skTatrabankaTransfer(text string, zone *time.Location) ([]Transaction, error) {
	fields, err := skTatrabankaFields(text)
	if err != nil {
		return nil, err
	}

	// The VS of a card payment can be any reference of the shop, "order SS=1"
	// too, and its OK is no credit.
	if fields["AC"] != "" || fields["TXN"] != "" {
		return nil, errors.New("AC or TXN: a card payment, not a transfer")
	}

	m := movement{zone: zone, direction: "+"}
	m.Status = Pending

	// SHA-256 has 64 hex digits. A shorter one stands in the text of a reference,
	// which has at most 35 characters.
	if len(fields["HMAC"]) >= 64 {
		m.Status = Booked
	}

	return skTatrabankaPayment(m, fields)
}

var (
	skTatrabankaResult = regexp.MustCompile(`.* RES=.*`)

	skTatrabankaNames = regexp.MustCompile(
		`(?:^| )(MID|AMT|CURR|VS|SS|CS|REF|TXN|RES|ERROR_CODE|AC|TRES|CID|CC|RC|TID|TIMESTAMP|HMAC|ECDSA_KEY|ECDSA|SIGN)=`)
)

// skTatrabankaFields splits the first line with RES at the known names, since
// VS can hold spaces.
func skTatrabankaFields(text string) (map[string]string, error) {
	line := skTatrabankaResult.FindString(text)
	fields := map[string]string{}
	places := skTatrabankaNames.FindAllStringSubmatchIndex(line, -1)

	for i, place := range places {
		stop := len(line)
		if i+1 < len(places) {
			stop = places[i+1][0]
		}

		name := line[place[2]:place[3]]
		if _, seen := fields[name]; seen {
			return nil, fmt.Errorf("%s: printed twice", name)
		}

		fields[name] = strings.TrimSpace(line[place[1]:stop])
	}

	return fields, nil
}

// skTatrabankaCurrencies are the numbers of ISO 4217 that the manual lists. The
// mails about CPA and CB have no CURR.
var skTatrabankaCurrencies = map[string]string{
	"":    "",
	"203": "CZK",
	"208": "DKK",
	"348": "HUF",
	"756": "CHF",
	"826": "GBP",
	"840": "USD",
	"978": "EUR",
	"985": "PLN",
}

// skTatrabankaPayment reads the fields that the services share. The status of m
// is what OK means.
func skTatrabankaPayment(m movement, fields map[string]string) ([]Transaction, error) {
	switch fields["RES"] {
	case "OK":
	case "FAIL":
		m.Status = Rejected
	case "TOUT":
		m.Status = Pending
	default:
		return nil, fmt.Errorf("RES: %q is unknown", fields["RES"])
	}

	currency, ok := skTatrabankaCurrencies[fields["CURR"]]
	if !ok {
		return nil, fmt.Errorf("CURR: %q is unknown", fields["CURR"])
	}

	if fields["HMAC"] != "" && fields["AMT"] == "" {
		return nil, errors.New("AMT: missing") // only the form of 2009 has no sum
	}

	if fields["AMT"] != "" {
		fields["AMT"] += " " + currency
	}

	for _, field := range []label{
		{"AMT", value, (*movement).amount},
		{"VS", value, skTatrabankaVS},
		{"SS", value, (*movement).ss},
		{"CS", value, (*movement).ks},
		{"REF", value, (*movement).reference},
		{"CC", value, (*movement).card},
		{"TID", value, (*movement).bankReference},
		{"TIMESTAMP", value, skTatrabankaTimestamp},
	} {
		if fields[field.names] == "" {
			continue
		}

		if err := field.set(&m, fields[field.names]); err != nil {
			return nil, fmt.Errorf("%s: %w", field.names, err)
		}
	}

	return []Transaction{m.Transaction}, nil
}

// skTatrabankaVS reads VS, which holds any reference of the shop when the
// payment request had E2E=Y.
func skTatrabankaVS(m *movement, text string) error {
	if digits.MatchString(text) {
		return m.vs(text)
	}

	return m.reference(text)
}

func skTatrabankaTimestamp(m *movement, text string) error {
	moment, err := time.Parse("02012006150405", text) // UTC
	m.Date = Date{Time: moment.In(m.zone)}

	return err
}

// skTatrabankaStatement reads the decrypted settlement of card payments, a
// table with "|" and a row for each. The fee has a column of its own.
func skTatrabankaStatement(text string, zone *time.Location) ([]Transaction, error) {
	_, table, _ := strings.Cut(text, "Dátum zúčtovania|")
	header, rows, _ := strings.Cut("Dátum zúčtovania|"+table, "\n")
	names := strings.Split(header, "|")
	transactions := []Transaction{}

	for row := range strings.SplitSeq(rows, "\n") {
		if row == "" {
			continue
		}

		cells := strings.Split(row, "|")
		if len(cells) != len(names) {
			return nil, fmt.Errorf("a row with %d columns instead of %d", len(cells), len(names))
		}

		fields := map[string]string{}
		for i, name := range names {
			fields[name] = strings.TrimSpace(cells[i])
		}

		// Only sales were seen. The sign of a refund is not known.
		if fields["Typ trans."] != "Predaj" {
			return nil, fmt.Errorf("the kind of transaction (Typ trans.) %q is unknown", fields["Typ trans."])
		}

		m := movement{zone: zone, direction: "+"}
		m.Status = Booked
		m.Account = fields["Číslo učtu"] + "/" + fields["Kód banky"]
		m.Card = fields["Číslo karty"]
		m.Description = fields["Typ trans."]

		err := errors.Join(
			m.date(fields["Dátum zúčtovania"], "20060102"),
			m.amount(fields["Suma transakcie"]+" "+fields["Mena transakcie"]),
			m.vs(cmp.Or(fields["Variabilný symbol"], "0")),
		)
		if err != nil {
			return nil, err
		}

		transactions = append(transactions, m.Transaction)
	}

	return transactions, nil
}
