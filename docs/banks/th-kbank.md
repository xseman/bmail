# Kasikornbank, KBank (th-kbank)

| Fact      | Value                                                                                                         |
| --------- | ------------------------------------------------------------------------------------------------------------- |
| Country   | TH                                                                                                            |
| Service   | mails of the mobile application K PLUS with the result of an order [1]                                        |
| State     | active, seen 2026-11 [1]                                                                                      |
| Senders   | `KPLUS@kasikornbank.com`, name `K PLUS` [1]; DMARC `p=reject` [4]                                             |
| Languages | Thai and English in one mail                                                                                  |
| Checked   | 2026-12-26                                                                                                    |

`kasikornbank.com` refuses automated reading (403) and web.archive.org did not answer. The bank's pages were read on `support.linebk.com`,
which serves the same help.

## Switching it on

Not found. The help of K PLUS says only that the client changes the e-mail address in Setting [2], and that notifications inside the
application can be turned off by category in Application Settings [3]. Neither page mentions mails about orders.

## Formats

| Format id | Sent when                                       | Body    | Attachments | In use       | Evidence   | Sample |
| --------- | ----------------------------------------------- | ------- | ----------- | ------------ | ---------- | ------ |
| `kplus`   | a transfer or a bill payment in K PLUS succeeded | text   | none seen   | seen 2026-11 | `real` [1] | [`testdata/th-kbank/kplus`](../../testdata/th-kbank/kplus) |
| other results of an order | not known, the subject ends with `(Success)` | unknown | unknown | not known  | none       | none, unsupported |

### kplus

The Thai half comes first, the English one repeats it. The values are read from the English one:

```
Subject: Result of Funds Transfer (Success)

	Transaction Date: 19/11/2026  11:18:42
	Transaction Number: 016323211842COR12347
	From Account: xxx-x-x0000-x
	To Bank: BANK OF AYUDHYA
	To Account: 726-1-00000-0
	Account Name: EXAMPLE NAME
	Amount (THB): 1,000.00
	Fee (THB): 0.00
	Available Balance (THB): 1,234.56
```

| English                                  | Thai                          | Field                                       |
| ---------------------------------------- | ----------------------------- | ------------------------------------------- |
| `Subject: Result of Funds Transfer`, `Result of Payment` | `แจ้งผลการทำรายการโอนเงิน` | `description`; `(Success)` is `booked` |
| `Transaction Date`                       | `วันที่ทำรายการ`              | `date`, day before month                    |
| `Transaction Number`                     | `เลขที่รายการ`                | `bankReference`                             |
| `From Account`, `Paid From Account`      | `โอนเงินจากบัญชี`             | `account`, masked as the bank prints it     |
| `To Bank`                                | `ธนาคารผู้รับเงิน`            | `counterpartyBank`                          |
| `To Account`                             | `เพื่อเข้าบัญชี`              | `counterpartyAccount`                       |
| `Account Name`, `Company Name`           | `ชื่อบัญชี`                   | `counterpartyName`                          |
| `Amount (THB)`                           | `จำนวนเงิน (บาท)`             | `amount`, always a debit                    |
| `Fee (THB)`                              | `ค่าธรรมเนียม (บาท)`          | not read, it is not a part of the amount    |
| `Available Balance (THB)`                | `ยอดถอนได้ (บาท)`             | `availableBalance`                          |

A bill payment has `REFERENCE 1`, `MerchantID` or `MERCHANTNO.1` below the company. They differ by the company and are not read.
Subjects: `Result of Funds Transfer (Success)`, `Result of Bill Payment (Success)`.

## Gaps

- Money that came in, a failed order and a card payment: no mail found. Searched GitHub, see
  [implementations](../research/implementations-world.md).
- Which kinds the bank offers by e-mail, how they are switched on, and a page that names the sender.

## Sources

Read 2026-12-26.

1. <https://github.com/leprechaun/kbank-email-notifications-lambda/tree/de968889d7ff7612d9eef70f47d7e2f63ff59879>
2. <https://support.linebk.com/en/personal/Digital-banking/Pages/KPLUS.aspx>
3. <https://support.linebk.com/en/personal/Digital-banking/kplus/help/Pages/notifications.html>, last changed 2021-08-05
4. DNS answers for `kasikornbank.com`
