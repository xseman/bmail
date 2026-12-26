# MariBank (sg-maribank)

| Fact      | Value                                                                                                          |
| --------- | -------------------------------------------------------------------------------------------------------------- |
| Country   | SG                                                                                                             |
| Service   | "Product Transaction Alerts" in the application, by push, SMS or e-mail [1][4]                                 |
| State     | active                                                                                                         |
| Senders   | `notifications@maribank.sg` [5]; DMARC `p=reject` [6]                                                          |
| Languages | English                                                                                                        |
| Checked   | 2026-12-26                                                                                                     |

## Switching it on

MariBank app → Me → Manage Notifications [2]. The kinds are Deposits → Outgoing Transactions and Cards → Card Transactions [1].

| Kind                                | Default limit                                                 |
| ----------------------------------- | ------------------------------------------------------------- |
| payment with the Mari Credit Card   | SGD 100 [1]                                                   |
| outgoing from the Mari Savings Account | SGD 0.01 [1]                                               |
| incoming                            | no limit is mentioned, e-mail is one of the channels [4]      |

For the notices of all card payments lower the limit in Loans and Credit Cards → Credit Card Transactions → Notification Threshold [3].
Clients of Business Banking get alerts for all sums [1].

## Formats

| Format id | Sent when                                       | Body    | Attachments | In use           | Evidence   | Sample |
| --------- | ----------------------------------------------- | ------- | ----------- | ---------------- | ---------- | ------ |
| `card`    | payment with a credit card, repayment of the card | HTML  | none seen   | seen 2026-11, 2026-12 | `real` [5] | [`testdata/sg-maribank/card`](../../testdata/sg-maribank/card) |
| outgoing from the savings account | see above [1]           | unknown | unknown     | offered 2026     | none       | none, unsupported |
| incoming to the savings account   | see above [4]           | unknown | unknown     | offered 2026     | none       | none, unsupported |

### card

```
You have made a payment to JMS*SAMPLESTORE on your credit card ending 5096 with 0% FX fees.

Transaction Time:

09 Dec 2026 14:04 SGT

Amount:

JPY 2,480

If this was an unauthorised request, lock your card in-app by following the steps below and call our hotline immediately.
```

```
We have received a payment for your Mari Credit Card.

Transaction Time:

03 Dec 22:11 SGT

Payment Amount:

SGD 612.40
```

| Text                                         | Field                                                                       |
| -------------------------------------------- | --------------------------------------------------------------------------- |
| `You have made a payment to …`               | `pending` debit, `counterpartyName`                                         |
| `on your credit card ending 5096`            | `card`                                                                      |
| `We have received a payment for your Mari Credit Card` | `booked` credit, `description`; the mail does not state the card     |
| `Transaction Time`                           | `date` of a payment; a repayment has no year, so there is no `date`         |
| `Amount`, `Payment Amount`                   | `amount`, `currency`                                                        |

A payment abroad states the sum in the currency of the shop only, not what the bank will charge.
Subjects: `Awesome! Your payment is successful`, `Your Mari Credit Card repayment has been received` [5].

The bank reports a changed e-mail address from the same sender. It is no movement and is refused.

## Gaps

- Refund, cancelled payment and the notices of the savings account and of the debit card: no mail found. Searched GitHub.
- The source has a payment of `JPY 1`, which looks like a check of the card. Nothing in the text tells it from a purchase [5].
- The bank's pages do not name the sender. Searched [1] to [4].

## Sources

Read 2026-12-26.

1. <https://www.maribank.sg/help-centre/article/10047-can-i-customise-how-i-receive-transaction-alerts>
2. <https://www.maribank.sg/help-centre/article/10028-how-can-i-manage-my-notifications-and-alerts-preferences>
3. <https://www.maribank.sg/help-centre/article/10394-how-do-i-change-my-card-transaction-notification-alert-threshold>
4. Last updated 16 December 2024: <https://www.maribank.sg/info/e-payment-user-protection-guidelines>
5. <https://github.com/delishad21/fortuna/tree/2a8a92091eca7d9d7c741466e4a28fe9d517d896/services/data-service/src/modules/email-ingest/fixtures/maribank>
6. DNS answers for `maribank.sg`
