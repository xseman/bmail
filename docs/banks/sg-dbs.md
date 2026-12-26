# DBS and POSB (sg-dbs)

| Fact      | Value                                                                                                              |
| --------- | ------------------------------------------------------------------------------------------------------------------ |
| Country   | SG; POSB is a brand of the same bank and shares its alerts                                                         |
| Service   | "Notifications" of digibank and "Manage Notifications" of DBS PayLah!, by e-mail, push and SMS, free [1][2][4]     |
| State     | active                                                                                                             |
| Senders   | `ibanking.alert@dbs.com`, `paylah.alert@dbs.com`, `DBSAlert@dbs.com` for cash [6]; SPF `-all`, DMARC `p=quarantine` [10] |
| Languages | English                                                                                                            |
| Checked   | 2026-12-26                                                                                                         |

The bank's pages for personal clients do not name the senders. Its page for companies names two other addresses at `dbs.com` [5].

## Switching it on

| Where                                                                   | What                                                      |
| ----------------------------------------------------------------------- | --------------------------------------------------------- |
| digibank mobile → More → Manage Notifications → Accounts or Cards [1]   | channel and the lowest sum for each kind                  |
| digibank Online → Your Profile → Profile & Settings → Notifications [1] | the same                                                  |
| PayLah! → More → Settings → Manage Notifications → Outgoing Payments [2] | e-mail on or off and its limit; 0 sends every payment    |

E-mail and push cannot be turned off for digital transactions. The default limit is S$100 for transfers and S$500 for cards, so smaller
movements send no mail until the client lowers it. Recurring card payments send none at all [1].

## Formats

| Format id | Sent when                                                   | Body | Attachments | In use           | Evidence        | Sample |
| --------- | ----------------------------------------------------------- | ---- | ----------- | ---------------- | --------------- | ------ |
| `alert`   | transfers, PayNow, bills, cards, NETS QR, GIRO, cash, PayLah! | HTML | none seen  | seen 2021 to 2026-12 | `real` [6]–[9] | [`testdata/sg-dbs/alert`](../../testdata/sg-dbs/alert) |
| PayLah! top-up and PayLah! limit | top-up of the wallet, limit reached  | HTML | none seen   | seen 2026        | `real` [6]      | none, unsupported |
| overseas transfer, eNETS, cheque, demand draft | outgoing [3]           | unknown | unknown  | offered 2024     | none            | none, unsupported |
| set-up of GIRO or of a standing instruction | no movement [3]           | unknown | unknown  | offered 2024     | none            | none, unsupported |

### alert

An outgoing payment, a payment by card and money that came in:

```
We refer to your PAYNOW dated 18 Nov. We are pleased to confirm that the transaction was completed.
Date & Time: 18 Nov 11:57 (SGT)
Amount: SGD42.50
From: DBS Multiplier Account A/C ending 3307
To: TAN AH KOW (MOBILE ending 1234)
```

```
We refer to your card transaction request dated 27/11/26. We are pleased to confirm that the transaction was completed.
```

```
Transaction Ref: IEBGPP00000000001
You have received SGD 1500.00 via FAST transfer on 14 Nov 2025 09:16 SGT.
From: EXAMPLE PERSON
To: Your DBS/ POSB account ending 7777
```

| Text                                             | Field                                                                              |
| ------------------------------------------------ | ---------------------------------------------------------------------------------- |
| `We refer to your …`, `Your … was successful`    | `booked` debit, the kind goes to `description`                                     |
| `your card transaction request dated 27/11/26`   | `pending` debit; the only outgoing kind with a year                                |
| `You have received …`                            | `booked` credit; sum, kind and date are in the sentence                            |
| `Date & Time`                                    | `date` of a card payment only; elsewhere it has no year, so there is no `date`     |
| `Amount`, `Payment amount`                       | `amount`; `S$` is SGD                                                             |
| `From`                                           | `account` or `card`; a PayLah! wallet has only a phone number and is left out       |
| `To`, `Paying to`                                | `counterpartyName`, for a funds transfer also `counterpartyAccount`                |
| `Transaction Ref`, `Bill Reference number`       | `bankReference`, `reference`                                                       |
| `A cash amount of … was withdrawn using your DBS/POSB card ending 6640` | `booked` debit with `card`, no `date`                 |

Label and value stand on one line or on two. The cash mail declares HTML and has no tag in it.
Subjects seen: `digibank Alerts - You've received a transfer`, `Notification Alert for Cash Withdrawal` [6].

The bank sends changes of the alert settings from the same address and in the form of a transfer. They are refused.

## Gaps

- The year of an outgoing payment: take it from the `Date` header.
- A refund on a card and a payment in another currency: no mail found.
- Text of the unsupported kinds of the bank account. Searched the bank's pages and GitHub, see
  [implementations](../research/implementations-world.md).

## Sources

Read 2026-12-26.

1. <https://www.dbs.com.sg/personal/support/bank-ibanking-notification-alerts.html>
2. <https://www.dbs.com.sg/personal/support/bank-ssb-paylah-manage-notifications.html>
3. <https://www.dbs.com.sg/ibanking/help/manage-alerts.html>, last changed 2024-03-05
4. <https://www.dbs.com.sg/iwov-resources/pdf/deposits/bank-with-ease/transaction-alerts/transaction_alerts_faq.pdf>
5. <https://www.dbs.com.sg/sme/day-to-day/ways-to-bank/alerts>
6. <https://github.com/delishad21/fortuna/tree/2a8a92091eca7d9d7c741466e4a28fe9d517d896/services/data-service/src/modules/email-ingest/fixtures/dbs> and the folder `paylah` next to it
7. <https://github.com/shyamsundar2007/lunchsync-sg/blob/e056b6b20f9ba026747aceb242df5718b880c833/tests/test_card_alerts.py#L272>
8. <https://github.com/nicholaslimck/actual-transaction-automation/blob/3d1d3aa987549615a2c99c4506fda6da42c56cea/tests/test_dbs.py>
9. <https://github.com/aniruddha-adhikary/dbs-transaction-email-parser/tree/273a9c14a9fd3a23616e90ed2f18c60a430c88d1>
10. DNS answers for `dbs.com`
