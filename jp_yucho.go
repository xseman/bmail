package bmail

import (
	"errors"
	"regexp"
)

var jpYucho = bank{
	id:      "jp-yucho",
	domains: []string{"jp-bank.japanpost.jp"},
	zone:    mustZone("Asia/Tokyo"),
	formats: []format{
		{
			name:  "debit",
			mark:  regexp.MustCompile(`ゆうちょデビットのご利用を受け付けました。`),
			parse: jpYuchoDebit.once(regexp.MustCompile(`(?m)^利用金額 `)),
		},
	},
}

// jpYuchoDebit reports a provisional sum: date, shop, sum, currency and approval
// number. How a payment in another currency looks is not known.
var jpYuchoDebit = layout{
	heading: regexp.MustCompile(`(?m)\A利用日時 +(.+)\n利用店舗 +(.+)\n利用金額 +([\d,]+円)\n利用通貨 +JPY\n承認番号 +\d+$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.CounterpartyName = head[2]

		return errors.Join(m.date(head[1], "2006/1/2 15:04:05"), m.amount(head[3]))
	},
}
