# Citibank Singapore (sg-citi)

| Fact      | Value                                                                                                            |
| --------- | ---------------------------------------------------------------------------------------------------------------- |
| Country   | SG                                                                                                               |
| Service   | "Service and transaction alerts", "Citi Alerts" in Citibank Online, by push, e-mail and SMS [1]                  |
| State     | active; push is the main channel, "some of the alerts" also come by e-mail [1]                                   |
| Senders   | `alerts@citibank.com.sg` [2][3][4]; SPF `-all`, DMARC `p=reject` [5]                                             |
| Languages | English                                                                                                          |
| Checked   | 2026-12-26                                                                                                       |

The bank publishes the addresses it writes from. The others are for statements, advices, service and marketing [2].

## Switching it on

Citi Mobile App → Manage alert preferences. Clients of the International Personal Bank: Citibank Online → Citi Alerts [1].

Push and e-mail are the default, the client can add an SMS to some alerts. The bank does not say which alerts have an e-mail, nor from
which sum they are sent [1].

## Formats

| Format id | Sent when                       | Body                | Attachments | In use            | Evidence      | Sample |
| --------- | ------------------------------- | ------------------- | ----------- | ----------------- | ------------- | ------ |
| `card`    | charge on a credit card         | text and HTML       | none seen   | seen 2026-10, 2026-11 | `real` [3][4] | [`testdata/sg-citi/card`](../../testdata/sg-citi/card) |
| PayNow out, online payments and transfers | outgoing [1]  | unknown | unknown | offered 2026    | none          | none, unsupported |
| ATM cash withdrawal, debit card | outgoing [1]            | unknown | unknown     | offered 2026      | none          | none, unsupported |
| GIRO, interbank transfer, standing instruction, cheque | outgoing [1] | unknown | unknown | offered 2026 | none      | none, unsupported |

The list of the bank has the outgoing kinds only. It does not say whether an e-mail goes with each of them.

### card

```
We would like to inform you that there is a charge made on your Citi Rewards Card:

Account number: XXXX-XXXX-XXXX-3333

Transaction date: 10/10/26

Transaction time: 15:02:46

Transaction amount: SGD69.00

Transaction details : EXAMPLE STORE SINGAPORE SGP

If you did not make this request, please call our hotline immediately.
```

| Text                                    | Field                                                       |
| --------------------------------------- | ----------------------------------------------------------- |
| `there is a charge made on your Citi …` | `pending`, a debit                                          |
| `Account number`, `Account Number`      | `card`, masked as the bank prints it                        |
| `Transaction date`, `Transaction time`  | `date`; the day is before the month                         |
| `Transaction amount`                    | `amount`, `currency`                                        |
| `Transaction details`                   | `counterpartyName`, with the place and the country          |

Subject: `Citi Alerts - Credit Card/Ready Credit Transaction` [3][4]. The two parts of a mail differ in the case of the labels, the spaces
and the greeting. The sample above is the HTML part.

## Gaps

- Refunds, reversals and a payment in another currency: no mail found.
- Text of the other kinds. The source has one more mail from the bank, a change of the e-mail address, which is no movement [3].
- Which alerts have an e-mail, and their limits. Searched the pages below and the page of the mobile application.

## Sources

Read 2026-12-26.

1. <https://www.citibank.com.sg/personal-banking/online-services/push-notifications>
2. <https://www.citibank.com.sg/personal-banking/online-services/secure-banking/online-security-tips/>
3. <https://github.com/delishad21/fortuna/tree/2a8a92091eca7d9d7c741466e4a28fe9d517d896/services/data-service/src/modules/email-ingest/fixtures/citi>
4. <https://github.com/shyamsundar2007/lunchsync-sg/blob/e056b6b20f9ba026747aceb242df5718b880c833/tests/test_card_alerts.py#L74>
5. DNS answers for `citibank.com.sg`
