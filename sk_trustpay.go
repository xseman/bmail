package bmail

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// skTrustpay is a gateway where the merchant has an account, today under the name
// finby. Its manual does not name the sender: these are its own domains, which
// share one list of mail servers.
var skTrustpay = bank{
	id:      "sk-trustpay",
	domains: []string{"finby.eu", "finby.com", "trustpay.eu"},
	zone:    mustZone("Europe/Bratislava"),
	formats: []format{
		{name: "notification", mark: skTrustpayStart, parse: skTrustpayNotification},
	},
}

var skTrustpayStart = regexp.MustCompile(`\{\s*"AccountId"\s*:`)

// skTrustpayNotification reads the JSON about a bank transfer or a card payment.
func skTrustpayNotification(text string, zone *time.Location) ([]Transaction, error) {
	fields, err := skTrustpayFields(text[skTrustpayStart.FindStringIndex(text)[0]:])
	if err != nil {
		return nil, err
	}

	m := movement{zone: zone}

	switch fields["ResultCode"] {
	case "0":
		m.Status = Booked
	case "2", "3", "4", "5": // announced, authorised, processed, not captured
		m.Status = Pending
	default:
		return nil, fmt.Errorf("the ResultCode %q is unknown", fields["ResultCode"])
	}

	switch fields["Type"] {
	case "CRDT":
		m.direction = "+"
	case "DBIT":
		m.direction = "-"
	default:
		return nil, fmt.Errorf("the Type %q is unknown", fields["Type"])
	}

	m.Account = fields["AccountId"]
	m.Card = fields["CardMask"]
	m.CounterpartyAccount = fields["CounterAccount"]
	m.CounterpartyName = fields["CounterAccountName"]
	m.BankReference = cmp.Or(fields["PaymentId"], fields["PaymentRequestId"]) // a transfer or a card

	err = errors.Join(m.amount(fields["Amount"]+" "+fields["Currency"]), m.reference(fields["Reference"]))
	if err != nil {
		return nil, err
	}

	return []Transaction{m.Transaction}, nil
}

// skTrustpayFields reads a flat object whose values are strings or numbers. A
// name printed twice is an error, json.Unmarshal would take the last one.
func skTrustpayFields(text string) (map[string]string, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()

	if _, err := decoder.Token(); err != nil {
		return nil, err
	}

	fields := map[string]string{}

	for decoder.More() {
		name, err := decoder.Token()
		if err != nil {
			return nil, err
		}

		content, err := decoder.Token()
		if err != nil {
			return nil, err
		}

		if _, nested := content.(json.Delim); nested {
			return nil, fmt.Errorf("%v: no plain value", name)
		}

		if _, seen := fields[fmt.Sprint(name)]; seen {
			return nil, fmt.Errorf("%v: printed twice", name)
		}

		fields[fmt.Sprint(name)] = fmt.Sprint(content)
	}

	_, err := decoder.Token()

	return fields, err
}
