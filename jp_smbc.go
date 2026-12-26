package bmail

import (
	"errors"
	"regexp"
)

var jpSMBC = bank{
	id:      "jp-smbc",
	domains: []string{"smbc.co.jp"},
	zone:    mustZone("Asia/Tokyo"),
	formats: []format{
		{name: "account", mark: regexp.MustCompile(jpSMBCSentence), parse: jpSMBCAccount.read},
	},
}

const jpSMBCSentence = `三井住友銀行より、(?:以下の(振込入金)|キャッシュカードでの出金|口座引落し)についてお知らせします。`

// jpSMBCAccount is a transfer that came in, with the name of the payer, or money
// that left the account. The customer decides whether the mail has the line with
// the account.
var jpSMBCAccount = layout{
	heading: regexp.MustCompile(`(?m)\A` + jpSMBCSentence + `\n+` +
		`(?:[入出]金口座 *： *.+ 口座番号(\d+)\n)?[入出]金日 *： *(.+)\n出?金額 *： *([\d,]+円)\n内容 *： *(?:(振込) (.+)|(.+))$`),
	open: func(m *movement, head []string) error {
		m.Status = Booked
		m.Account = head[2]
		m.Description = head[5] + head[7]
		m.CounterpartyName = head[6]

		m.direction = "-"
		if head[1] != "" {
			m.direction = "+"
		}

		return errors.Join(m.date(head[3], "2006年1月2日"), m.amount(head[4]))
	},
}
