package bmail

import (
	"errors"
	"regexp"
)

// The card company of SMBC writes about its credit cards and about the debit
// cards of the bank.
var jpSMBCCard = bank{
	id:      "jp-smbccard",
	domains: []string{"smbc-card.com", "vpass.ne.jp"},
	zone:    mustZone("Asia/Tokyo"),
	formats: []format{
		{
			name:  "debit",
			mark:  regexp.MustCompile(`お客様のカードご利用内容（デビットモード）をお知らせいたします。`),
			parse: jpSMBCCardDebit.once(jpSMBCCardSum),
		},
		{
			name:  "credit",
			mark:  regexp.MustCompile(`お客様のカードご利用内容をお知らせいたします。`),
			parse: jpSMBCCardCredit.once(jpSMBCCardSum),
		},
	},
}

// jpSMBCCardSum stands below the name of the shop.
var jpSMBCCardSum = regexp.MustCompile(`(?m)^◇利用金額 *：`)

// jpSMBCCardDebit reports an authorisation: date, shop, sum and approval number.
var jpSMBCCardDebit = layout{
	heading: regexp.MustCompile(`(?m)\A◇利用日 *：(.+)\n◇利用先 *：(.+)\n◇利用金額 *：([\d,]+円)\n◇承認番号 *：\d+$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.direction = "-"
		m.CounterpartyName = head[2]

		return errors.Join(m.date(head[1], "2006/1/2 15:04:05"), m.amount(head[3]))
	},
}

// jpSMBCCardCredit adds the kind of the payment. A refund has a minus.
var jpSMBCCardCredit = layout{
	heading: regexp.MustCompile(`(?m)\A◇利用日 *：(.+)\n◇利用先 *：(.+)\n◇利用取引 *：(.+)\n◇利用金額 *：(-?)(.+)$`),
	open: func(m *movement, head []string) error {
		m.Status = Pending
		m.CounterpartyName = head[2]
		m.Description = head[3]

		m.direction = "-"
		if head[4] != "" {
			m.direction = "+"
		}

		return errors.Join(m.date(head[1], "2006/1/2 15:04"), m.amount(head[5]))
	},
}
