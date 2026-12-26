package bmail

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
)

var skVUB = bank{
	id:      "sk-vub",
	domains: []string{"vub.sk"},
	zone:    mustZone("Europe/Bratislava"),
	formats: []format{
		{
			name:  "eplatby",
			mark:  regexp.MustCompile(`(?m)^D\S{0,2}tum: +[\d.]+\n(?:Na|Z) \S*(?:et|tu): `),
			parse: skVUBEplatbyFile,
		},
		{
			name: "eplatby",
			mark: regexp.MustCompile(`(?m)^v prílohe e-mailu Vám zasielame "Informácia o realizácii prevodu za tovar`),
			parse: func(string, *time.Location) ([]Transaction, error) {
				return nil, errEncrypted
			},
		},
		{
			name:  "notice",
			mark:  regexp.MustCompile(`(?m)^na účte SK\d{22} dňa .+ transakcia vo výške `),
			parse: skVUBNotice.read,
		},
	},
}

// skVUBEplatbyFile reads the decrypted attachment. Its letters with diacritics
// often come damaged or not at all, so none of them is read.
func skVUBEplatbyFile(text string, zone *time.Location) ([]Transaction, error) {
	ascii := strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			return -1
		}

		return r
	}, text)

	return skVUBEplatby.read(ascii, zone)
}

// skVUBEplatby tells a merchant about a payment to them. Each label stands
// without the letters with diacritics and without the marks alone.
var skVUBEplatby = layout{
	heading: regexp.MustCompile(`(?m)\ADa?tum: +([\d.]+)$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending // until Stav says more
		m.direction = "+"

		return m.date(head[1], "2.1.2006")
	},
	labels: []label{
		{"Na et|Na ucet", value, (*movement).account},
		{"Suma", value, (*movement).amount},
		{"Z tu|Z uctu", value, (*movement).otherAccount},
		{"VS", value, (*movement).vs},
		{"S|SS", value, (*movement).ss},
		{"KS", value, (*movement).ks},
		{"Stav", value, skVUBState},
	},
}

// skVUBState knows only the word for a payment that went through. The bank sends
// a mail about a failed one too, and nobody showed its word.
func skVUBState(m *movement, text string) error {
	if text != "zrealizovan" && text != "zrealizovany" {
		return fmt.Errorf("%q is unknown", text)
	}

	m.Status = Booked

	return nil
}

var skVUBNotice = layout{
	heading: regexp.MustCompile(
		`(?m)\Ana účte (SK\d{22}) dňa ([\d.]+ o [\d:]+) bola zrealizovaná (.+) transakcia vo výške (.+)$`),
	open: func(m *movement, head []string) error {
		if head[3] != "kreditná" {
			return fmt.Errorf("the direction %q is unknown", head[3])
		}

		m.Status = Booked
		m.Account = head[1]
		m.direction = "+"

		return errors.Join(m.date(head[2], "2.1.2006 o 15:04:05"), m.amount(head[4]))
	},
	labels: []label{
		{"Použiteľný zostatok", value, (*movement).available},
		{"Účet partnera", value, (*movement).otherAccount},
		{"Variabilný symbol", value, (*movement).vs},
		{"Konštantný symbol", value, (*movement).ks},
		{"Špecifický symbol", value, (*movement).ss},
		{"Popis", payer, (*movement).message},
		{"V prípade otázok sú Vám k dispozícii", end, nil},
	},
}
