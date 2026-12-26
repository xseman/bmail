package bmail

import (
	"errors"
	"regexp"
)

var vnVIB = bank{
	id:      "vn-vib",
	domains: []string{"vib.com.vn"},
	zone:    mustZone("Asia/Ho_Chi_Minh"),
	formats: []format{
		{
			name:  "card",
			mark:  regexp.MustCompile(`(?m)^Thông báo giao dịch Thẻ tín dụng `),
			parse: vnVIBCard.read,
		},
	},
}

// vnVIBCard reads the card, its holder, the kind of transaction, the sum, the
// time and the merchant. Only the kind tells the direction, and only a payment
// for goods and services was seen.
var vnVIBCard = layout{
	heading: regexp.MustCompile(`(?m)\ASố thẻ: (\S+)\n+Chủ thẻ: .+\n+Giao dịch: (Thanh toán dịch vụ - hàng hóa)\n+` +
		`Giá trị: ([\d,.]+ [A-Z]{3})\n+Vào lúc: (.+)\n+Tại (.+)$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.Card = head[1]
		m.Description = head[2]
		m.CounterpartyName = head[5]

		return errors.Join(m.amount(head[3]), m.date(head[4], "15:04 2/1/2006"))
	},
}
