# RBC Royal Bank (ca-rbc)

| Fact      | Value                                                                                                                  |
| --------- | ---------------------------------------------------------------------------------------------------------------------- |
| Country   | CA                                                                                                                     |
| Service   | "Alerts" by e-mail, SMS or push, free, for personal and small business clients [1]                                     |
| State     | active                                                                                                                 |
| Senders   | not shown in the mails [4]; `alerts@rbc.com` stands only in a test of another application [6]; `rbc.com` has SPF `-all`, DMARC `p=reject` [5] |
| Languages | English seen; French not seen                                                                                          |
| Checked   | 2026-12-26                                                                                                             |

## Switching it on

Online Banking → Profile & Account Settings → Alerts and notifications [2], or Message/Alerts → Alert Centre → Alert Settings [3].
In the app: More → Settings → Manage Alerts [2]. The bank describes both paths.
With "Do Not Disturb" the alerts wait for the end of the chosen hours [1].

## Formats

| Format id | Sent when                                       | Body | Attachments | In use                  | Evidence   | Sample |
| --------- | ----------------------------------------------- | ---- | ----------- | ----------------------- | ---------- | ------ |
| `alert`   | deposit, withdrawal, card purchase, card credit, card payment | HTML | none seen | seen 2025-06 to 2025-09 | `real` [4] | [`testdata/ca-rbc/alert`](../../testdata/ca-rbc/alert) |
| Low Balance, Approaching Credit Limit | the limit is crossed, at once [1] | unknown | unknown | offered 2026 | none | none, unsupported |
| Bill Payment Due | 3, 5, 7 or 10 days before [1]             | unknown | unknown | offered 2026        | none       | none, unsupported |

### alert

```
A deposit of $2.65  was made to your bank account Savings on September 04, 2025. The full details of this transaction are below:
A withdrawal of $110.84  was debited from your bank account Savings.
A payment for $415.54  has been made to your credit card ************1001.
As requested, we’re letting you know that a purchase of $1.77 was made on your RBC Royal Bank credit card account ************1001  on September 15, 2025 towards TIM HORTONS #0000.
… your RBC Royal Bank credit card account ************1001  was credited for $840.72 on June 10, 2025 from SOME MERCHANT.
```

Below the sentence stands a table, and the values are read from it:

```
Account:
************1001
Purchase Amount:
$1.77
Transaction Date:
September 15, 2025
Transaction Description:
TIM HORTONS #0000
Thank you!
```

| Text                                                     | Field                                                                       |
| -------------------------------------------------------- | --------------------------------------------------------------------------- |
| `deposit`, `withdrawal`                                  | `description` and the sign of `amount`; booked                              |
| `payment` for the credit card                            | `description`; booked credit of the card                                    |
| `purchase`                                               | `description`; pending debit                                                |
| `credited`                                               | `description`; booked credit, its sum is also called `Purchase Amount`      |
| `Account`                                                | `account`, the client's name for it; for a card its masked number in `card` |
| `Deposit`, `Withdrawal`, `Payment`, `Purchase Amount`    | `amount`; `$` is read as CAD                                                |
| `Transaction Date`                                       | `date`, a day without a time                                                |
| `Transaction Description`                                | `counterpartyName`                                                          |

Subjects: `Deposit Notice`, `Withdrawal Warning`, `You made a purchase.`, `You received a credit`, `Payment Made` [4].
A purchase can come with an empty `Account` and without the sum in the sentence; the table still has the sum.

## Gaps

- The sender in the mails was replaced by their author, and the bank's pages do not name one.
- The currency of a purchase abroad: only `$` was seen.
- French mails and the text of the unsupported alerts. Searched [1] to [3], the terms for business alerts and GitHub.

## Sources

Read 2026-12-26. The bank's pages print no date.

1. <https://www.rbcroyalbank.com/onlinebanking/bankingusertips/learn-more/alertcentre-faq.html>
2. <https://www.rbcroyalbank.com/dms/digital/banking-services/alerts/index.html>
3. <https://www.rbcroyalbank.com/ways-to-bank/banking-services/alerts/manage/index.html>
4. <https://github.com/xhos/nagomi-email-parser/tree/c131f0c7a0f1ce26e9ff8b19ef8d4f607aca0bde/internal/email/rbc/testdata>, subjects in the parsers next to it
5. DNS answers for `rbc.com`
6. <https://github.com/viberific/Covault/blob/19921a825ef64de4147b73009526f62dba40752d/test/__tests__/regressions/emailCaptureSafety.test.ts#L47>
