# HSBC Singapore (sg-hsbc)

| Fact      | Value                                                                                                                 |
| --------- | --------------------------------------------------------------------------------------------------------------------- |
| Country   | SG                                                                                                                    |
| Service   | "Transaction alerts" by push and e-mail, or by SMS and e-mail without the application [1][2]                          |
| State     | active, mandatory for the client [2]                                                                                  |
| Senders   | `HSBC.Bank.Singapore.Limited@notification.hsbc.com.hk`, a domain of Hong Kong [3]; SPF `~all`, no DMARC record of its own [4] |
| Languages | English                                                                                                               |
| Checked   | 2026-12-26                                                                                                            |

## Switching it on

The alerts are on and cannot be turned off. The client changes only the lowest sum: in the HSBC Singapore app or by phone [1], or by
a form [2].

| Product                                   | Default limit |
| ----------------------------------------- | ------------- |
| credit cards                              | SGD 500 [1][2] |
| debit cards, deposit accounts, credit lines | SGD 100 [2] |

A payment below the limit sends no mail. Until December 2023 the limit of credit cards was SGD 1,000 [1].

## Formats

| Format id | Sent when                       | Body | Attachments | In use       | Evidence   | Sample |
| --------- | ------------------------------- | ---- | ----------- | ------------ | ---------- | ------ |
| `card`    | payment with a credit card      | HTML | none seen   | seen 2026-09 | `real` [3] | [`testdata/sg-hsbc/card`](../../testdata/sg-hsbc/card) |
| debit card, deposit account, credit line | approved transaction from the limit up [2] | unknown | unknown | offered 2024 | none | none, unsupported |

### card

The mail is a table with two columns:

```
Please note there was a transaction made on your HSBC credit card.

Card Number         XXXX-XXXX-XXXX-0000
Transaction Date    12/SEP/2026
Transaction Time    10:20:30
Transaction Amount  SGD120.50
Description         TESTAIR10000000000001

You can also log on to the HSBC Singapore app to view your recent transactions.
```

| Text                                        | Field                                                                      |
| ------------------------------------------- | -------------------------------------------------------------------------- |
| `a transaction made on your HSBC credit card` | `pending`, a debit                                                       |
| `Card Number`                               | `card`, masked as the bank prints it                                       |
| `Transaction Date`, `Transaction Time`      | `date`; the month is an English shortcut in capitals                       |
| `Transaction Amount`                        | `amount`, `currency`                                                       |
| `Description`                               | `counterpartyName`; the number of a booking can stand right behind the name |

Subject: `Transaction Alerts  (Credit Card)`, with two spaces [3].

## Gaps

- A refund and a payment in another currency: no mail found, the heading would not tell a refund from a payment.
- Text of alerts for debit cards and accounts. Searched GitHub, see [implementations](../research/implementations-world.md).
- The bank's pages do not name the sender. Searched [1], [2], the security page and the questions about the app on `hsbc.com.sg`.

## Sources

Read 2026-12-26.

1. <https://www.hsbc.com.sg/credit-cards/card-security/>
2. "Transaction Alert Service Form", effective 1 March 2024: <https://www.hsbc.com.sg/content/dam/hsbc/sg/documents/sms-alert-service-form.pdf>
3. <https://github.com/nicholaslimck/actual-transaction-automation/blob/3d1d3aa987549615a2c99c4506fda6da42c56cea/tests/test_hsbc.py#L16>
4. DNS answers for `notification.hsbc.com.hk`
