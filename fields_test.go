package bmail

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseMoney(t *testing.T) {
	for text, want := range map[string]money{
		"1 243,29 EUR":             {"", "1243.29", "EUR"},
		"-1.234,56":                {"-", "1234.56", ""},
		"20,546.00":                {"", "20546.00", ""},
		"20,000 JPY":               {"", "20000", "JPY"},
		"10 000":                   {"", "10000.00", ""},
		"1'000.50 CHF":             {"", "1000.50", "CHF"},
		"1.000.000,5 Kč":           {"", "1000000.50", "CZK"},
		"CZK 1,234.75":             {"", "1234.75", "CZK"},
		"COP19.917,00":             {"", "19917.00", "COP"},
		"+ 5,00 €.":                {"+", "5.00", "EUR"},
		"EUR -5":                   {"-", "5.00", "EUR"},
		"\u22125,00 zł":            {"-", "5.00", "PLN"},
		"5,000円":                   {"", "5000", "JPY"},
		"000,50 EUR":               {"", "0.50", "EUR"},
		"1.234567 EUR":             {},
		"1.23.4":                   {},
		"1.234.56 EUR":             {}, // a point for thousands and for decimals
		"1.234,567":                {}, // two kinds of thousands
		"1 234.567":                {},
		"0,001 EUR":                {},
		"12 34,00":                 {},
		"x xxx,xx":                 {},
		"+-1":                      {},
		"100,50 JPY":               {},
		"1.234 KWD":                {},
		"CZK 1 EUR":                {},
		"":                         {},
		"5,00 EUR za obed":         {},
		"99999999999999999999 EUR": {},
	} {
		got, err := parseMoney(text)
		if got != want || (err == nil) != (want.value != "") {
			t.Errorf("%q: got %+v, %v, want %+v", text, got, err, want)
		}
	}
}

func TestDecimalMinor(t *testing.T) {
	for sum, want := range map[Decimal]int64{"-1243.29": -124329, "0.05": 5, "-5000": -5000} {
		got, err := sum.Minor()
		if err != nil || got != want {
			t.Errorf("%q: got %d, %v, want %d", sum, got, err, want)
		}
	}

	for _, sum := range []Decimal{"", "-", "1.5", "1,50", "99999999999999999999"} {
		if got, err := sum.Minor(); err == nil {
			t.Errorf("%q: got %d, want an error", sum, got)
		}
	}
}

func TestMovementDate(t *testing.T) {
	layouts := []string{"2.1.2006 15:04", "2.1.2006", "02.01.06"}

	for text, want := range map[string]string{
		"16.1.2015 12:11":   `"2015-01-16T12:11:00+01:00"`,
		"16. 07. 2015 2:11": `"2015-07-16T02:11:00+02:00"`,
		"07.12.2026":        `"2026-12-07"`,
		"07.12.26":          `"2026-12-07"`,
		"07.12.99":          `"2099-12-07"`,
	} {
		m := movement{zone: skTatrabanka.zone}
		if err := m.date(text, layouts...); err != nil {
			t.Errorf("%q: %v", text, err)
			continue
		}

		if got, err := json.Marshal(m.Date); err != nil || string(got) != want {
			t.Errorf("%q: got %s, %v, want %s", text, got, err, want)
		}
	}

	m := movement{zone: time.UTC}
	if err := m.date("31.2.2026", layouts...); err == nil {
		t.Errorf("got %v for a day that does not exist", m.Date)
	}
}

func TestSymbols(t *testing.T) {
	for text, want := range map[string][3]string{
		"/VS1234567890/SS9087654321/KS0308": {"1234567890", "9087654321", "0308"},
		"/KS0308/VS1":                       {"1", "", "0308"},
		"/VS/SS/KS":                         {},
		"/VS0000/SS12":                      {"", "12", ""},
		"/VS123456789012":                   {"123456789012", "", ""},
		"VS: 0012 ŠS:3":                     {"0012", "3", ""},
		"/VS1/VS2":                          {"1", "", ""},
		"VS123":                             {}, // nothing marks it
		"PVS: 1":                            {},
		"/VS12a":                            {},
		"NOTPROVIDED":                       {},
	} {
		vs, ss, ks := Symbols(text)
		if got := [3]string{vs, ss, ks}; got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestCutAccount(t *testing.T) {
	for text, want := range map[string][2]string{
		"1000000005/5500Firma s.r.o.":           {"1000000005/5500", "Firma s.r.o."},
		"19-2100000007/0710":                    {"19-2100000007/0710", ""},
		"SK7711000000002600000118 Vzorova Jana": {"SK7711000000002600000118", "Vzorova Jana"},
		"1100/000000-2600000118 (VZOROVA)":      {"1100/000000-2600000118", "(VZOROVA)"},
		"Vzorova Jana":                          {},
	} {
		account, rest, err := cutAccount(text)
		if got := [2]string{account, rest}; got != want || (err == nil) != (want[0] != "") {
			t.Errorf("%q: got %q, %v, want %q", text, got, err, want)
		}
	}
}

// TestStateAccount covers a name whose second line goes on with the number that
// the bank has printed.
func TestStateAccount(t *testing.T) {
	for _, test := range []struct {
		first, second string
		fits          bool
	}{
		{"", "1000000005/0800", true},
		{"1000000005", "1000000005/0800", true},
		{"1000000005/0800", "1000000005/0800", true},
		{"1000000005/0800", "1000000005", false},
		{"1000000005/0800", "1000000005/08009999", false},
		{"1000000005/0800", "1000000005/0800/9999", false},
		{"SK2411000000002600000003", "SK24110000000026000000031", false},
	} {
		field := test.first
		if err := stateAccount(&field, test.second); (err == nil) != test.fits {
			t.Errorf("%q after %q: got error %v", test.second, test.first, err)
		}
	}
}

func TestBalanceInAnotherCurrency(t *testing.T) {
	m := movement{Transaction: Transaction{Currency: "USD"}}

	if err := m.balance("1,00 EUR"); err != nil || m.Balance != "" {
		t.Errorf("got %q, %v, want no balance", m.Balance, err)
	}
}
