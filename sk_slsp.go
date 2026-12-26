package bmail

import (
	"errors"
	"fmt"
	"regexp"
	"time"
)

var skSLSP = bank{
	id:      "sk-slsp",
	domains: []string{"slsp.sk"},
	zone:    mustZone("Europe/Bratislava"),
	formats: []format{
		{
			name:  "sporopay",
			mark:  regexp.MustCompile(`(?m)^\d{6};\d{10};\d{4};`),
			parse: skSLSPSporoPay.read,
		},
		{
			name:  "notification",
			mark:  regexp.MustCompile(`(?m)^_+\n\d+ .+ \d{6} \d{6} .+$`),
			parse: skSLSPNotification.read,
		},
		{
			name: "notification",
			mark: regexp.MustCompile(`(?m)^Sifrovana sprava sa nachadza v prilohe\.`),
			parse: func(string, *time.Location) ([]Transaction, error) {
				return nil, errEncrypted
			},
		},
	},
}

// skSLSPSporoPayStates are the two results of a payment: the bank accepted the
// order, and it executed the order.
var skSLSPSporoPayStates = map[string]Status{
	"OK;OK":   Booked,
	"OK;NOK":  Pending,
	"NOK;NOK": Rejected,
}

// skSLSPSporoPay tells a merchant how a payment to them ended.
var skSLSPSporoPay = layout{
	heading: regexp.MustCompile(
		`(?m)\A(\d{6});(\d{10});(\d{4});([\d.]+);([A-Z]{3});(\d{10});(\d{10});([^;\n]*;[^;\n]*);[^;\n]*$`),
	open: func(m *movement, head []string) error {
		status, ok := skSLSPSporoPayStates[head[8]]
		if !ok {
			return fmt.Errorf("the result %q is unknown", head[8])
		}

		m.Status = status
		m.Account = head[1] + "-" + head[2] + "/" + head[3]
		m.direction = "+"

		return errors.Join(m.amount(head[4]+" "+head[5]), m.vs(head[6]), m.ss(head[7]))
	},
}

// skSLSPNotification is a page for a printer. Only one credit was seen, so the
// whole page above the balances must look like that one: a debit, a second
// movement or a new line is an error.
var skSLSPNotification = layout{
	heading: regexp.MustCompile(`(?m)\A\d+ (Bezhotovostný vklad) +(\d{6}) (\d{6}) +(.+)\n` +
		`([A-Z]{2}\d{2}[A-Z0-9]{11,30})(?: (.+))?\n` +
		`VS:(\d{10}) KS:(\d{10}) SS:(\d{10})\n+` +
		`_+\n` +
		`Názov účtu: (?:BU (\d{10})|.*)\n` +
		`Čas platnosti: .+\n` +
		`Vklady spolu: (.+)\n` +
		`Výbery spolu: 0\.00$`),
	open: func(m *movement, head []string) error {
		if head[4] != head[11] {
			return fmt.Errorf("the credit of %s is not the sum of all credits, %s", head[4], head[11])
		}

		m.Status = Booked
		m.Description = head[1]
		m.CounterpartyAccount = head[5]
		m.CounterpartyName = head[6]
		m.Account = head[10]
		m.direction = "+"

		err := errors.Join(m.amount(head[4]), m.vs(head[7]), m.ks(head[8]), m.ss(head[9]))

		// The page does not name the two dates, so different ones say nothing.
		if head[2] == head[3] {
			err = errors.Join(err, m.date(head[2], "020106"))
		}

		return err
	},
	labels: []label{
		{"Zostatok", value, (*movement).balance},
		{"Dispozostatok", value, (*movement).available},
	},
}
