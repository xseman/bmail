package bmail

import "regexp"

var thKbank = bank{
	id:      "th-kbank",
	domains: []string{"kasikornbank.com"},
	zone:    mustZone("Asia/Bangkok"),
	formats: []format{
		{
			name:  "kplus",
			mark:  regexp.MustCompile(`(?m)^เรื่อง แจ้งผลการทำรายการ(?:โอนเงิน|ชำระค่าสินค้าและบริการ) \(สำเร็จ\)$`),
			parse: thKbankKplus.read,
		},
	},
}

// thKbankKplus reads the English half. The Thai one above it says the same.
var thKbankKplus = layout{
	heading: regexp.MustCompile(`(?m)\ASubject: Result of (Funds Transfer|Payment) \(Success\)$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.direction = "-"
		m.Description = head[1]

		return nil
	},
	labels: []label{
		{"Transaction Date", value, thKbankDate},
		{"Transaction Number", value, (*movement).bankReference},
		{"From Account|Paid From Account", value, (*movement).account},
		{"To Bank", value, (*movement).otherBank},
		{"To Account", value, (*movement).otherAccount},
		{"Account Name|Company Name", payer, (*movement).otherName},
		{"REFERENCE 1|MerchantID|MERCHANTNO.1", value, nil},
		{"Amount (THB)", value, thKbankAmount},
		{"Fee (THB)", value, nil},
		{"Available Balance (THB)", value, thKbankAvailable},
	},
}

func thKbankDate(m *movement, text string) error {
	return m.date(text, "2/1/2006 15:04:05")
}

func thKbankAmount(m *movement, text string) error {
	return m.amount(text + " THB")
}

func thKbankAvailable(m *movement, text string) error {
	return m.available(text + " THB")
}
