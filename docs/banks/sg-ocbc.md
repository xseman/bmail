# OCBC (sg-ocbc)

| Fact      | Value                                                                                                             |
| --------- | ----------------------------------------------------------------------------------------------------------------- |
| Country   | SG                                                                                                                |
| Service   | "e-Alerts", transaction alerts by e-mail, push and SMS [1]                                                        |
| State     | active                                                                                                            |
| Senders   | `notifications@ocbc.com` for the account, `noreply@notify.ocbc.com` for cards [3]; SPF `-all` on the second, DMARC `p=reject` on `ocbc.com` [5] |
| Languages | English                                                                                                           |
| Checked   | 2026-12-26                                                                                                        |

## Switching it on

OCBC app → More → Profile & app settings → Manage Notifications → Manage deposit e-Alerts or Manage card e-Alerts. In Internet Banking:
Customer Service → Manage e-Alerts. With a registered address the e-mails are on by default [1].

| Kind                                     | Default limit [1]                                    |
| ---------------------------------------- | ---------------------------------------------------- |
| outgoing transfers and payments          | S$0.01, cannot be changed                            |
| cash from an ATM in Singapore, NETS      | S$100                                                |
| credit and debit cards                   | S$500, can be lowered to S$0.01                      |

## Formats

| Format id | Sent when                                                   | Body          | Attachments | In use         | Evidence          | Sample |
| --------- | ----------------------------------------------------------- | ------------- | ----------- | -------------- | ----------------- | ------ |
| `card`    | payment with a card                                         | text, HTML    | none seen   | seen 2026      | `real` [2][3]     | [`testdata/sg-ocbc/card`](../../testdata/sg-ocbc/card) |
| `account` | PayNow, NETS QR, transfer, SRS contribution, deposit, withdrawal | not shown | not shown  | seen 2026      | `real` [3][4]  | [`testdata/sg-ocbc/account`](../../testdata/sg-ocbc/account) |
| overseas transfer, top-up of a prepaid card | outgoing [1]               | unknown       | unknown     | offered 2026   | none              | none, unsupported |
| reminder of a scheduled transfer | 3 days before [1]                    | unknown       | unknown     | offered 2026   | none              | none, unsupported |
| unsuccessful PayNow or SRS contribution | nothing moved [1]             | unknown       | unknown     | offered 2026   | none              | none, unsupported |
| time deposit, unit trusts, bonds, dividends | placement, order, event [1] | unknown     | unknown     | offered 2026   | none              | none, unsupported |

Cash from an ATM abroad and transfers at an ATM are reported by SMS only [1].

### card

```
We wish to inform you that SGD120.50 was charged at 10:20 on 12-Nov-26 to your card
(-0000) at TESTAIR.COM SINGAPORE SG.
```

`SGD120.50` is `amount`, `10:20 on 12-Nov-26` is `date`, `(-0000)` is `card` and the rest up to the full stop is `counterpartyName`.
A charge is `pending`. Subject: `Card Transaction Alert`.

### account

```
The following PayNow transfer has been made to JXXX TXX using his/her Mobile (+******1111)

Date : 17 Oct 2026
Time : 12:02 PM SGT
Amount : SGD 0.30
From your account : 360 Account (-000111)
Description : chicken raw
Reference number : 0000000000000001
```

| Text                                                          | Field                                                              |
| ------------------------------------------------------------- | ------------------------------------------------------------------ |
| `PayNow transfer has been made`, `NETS QR payment`            | `booked` debit                                                     |
| `We have received your request to make the following transfer` | `pending` debit, although the subject says "processed"             |
| `A deposit was made in your account`                          | `booked` credit                                                    |
| `A sum of … was withdrawn from your account (-123456) at …`   | `booked` debit, all values are in the sentence                     |
| `Date`, `Time`, `Date of Transfer`, `Date of deposit`         | `date`; a deposit can print the time alone, then there is no `date` |
| `From your account`, `Account that money was deposited in`    | `account`, last digits                                             |
| `To`, `To account : Name (-999999) at BANK`                   | `counterpartyName`, `counterpartyAccount`, `counterpartyBank`      |
| `Description`                                                 | `message`                                                          |
| `Reference`, `Description/reference no.`                      | `reference`                                                        |
| `Reference number`                                            | `bankReference`                                                    |
| `Mode of transfer`                                            | `description`, such as `GIRO`                                      |

Subjects: `PayNow transfer made`, `NETS QR payment made`, `You have sent money to … via PayNow-VPA UEN`,
`We have processed your funds transfer request`, `OCBC Alert: Your request to make an SRS contribution is successful`,
`OCBC Alert: Money has been deposited in your account`, `OCBC Alert: Deposit in your account`, `OCBC Alert Withdrawal Made` [3][4].

## Gaps

- The line breaks of a deposit, a transfer request and an SRS contribution: the source lost them, they are put before each label.
- The bank's pages do not name the senders. Searched [1] and the page about transaction alerts on `ocbc.com`.
- Text of the unsupported kinds. Searched GitHub, see [implementations](../research/implementations-world.md).

## Sources

Read 2026-12-26.

1. <https://www.ocbc.com/personal-banking/help-and-support/digital-banking/mobilepush>, "List of Transaction Alerts"
2. <https://github.com/Chenn02z/self-bot/blob/394317ae28706f9bffc85487d893cf6977154ebe/apps-script/Code.gs#L162>
3. <https://github.com/shyamsundar2007/lunchsync-sg/blob/e056b6b20f9ba026747aceb242df5718b880c833/tests/test_card_alerts.py>
4. <https://github.com/KT-afk/finance-tracker/blob/2cf7fe792a2965b65094035e7c0a8aa67da2ff25/tests/payment-alerts.test.ts>
5. DNS answers for `ocbc.com` and `notify.ocbc.com`
