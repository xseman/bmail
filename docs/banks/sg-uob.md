# UOB (sg-uob)

| Fact      | Value                                                                                                            |
| --------- | ---------------------------------------------------------------------------------------------------------------- |
| Country   | SG                                                                                                               |
| Service   | "Transaction alerts" by push and e-mail or by SMS and e-mail [1]                                                 |
| State     | active; since April 2025 the bank moves SMS alerts to push and e-mail [1]                                        |
| Senders   | `unialerts@uobgroup.com`, the only one for notifications by the bank's own words [1][5]; DMARC `p=reject` [7]    |
| Languages | English                                                                                                          |
| Checked   | 2026-12-26                                                                                                       |

## Switching it on

UOB TMRW → Services → Notification settings, or Personal Internet Banking → Account Services → Manage Notifications [1]. There is also a
paper form [3]. The e-mail goes with either of the two channels.

| Kind                                             | Default [1]                      |
| ------------------------------------------------ | -------------------------------- |
| online transfers, PayNow, QR, bills              | from S$100                       |
| card payments, cash from an ATM                  | from S$500                       |
| NETS by card, transfers and bills at an ATM, cheques | from S$1,000                 |
| first payment with a new card                    | always, cannot be changed        |
| GIRO and standing orders                         | off, S$1,000                     |
| refunds and reversals outside the application    | off, S$1,000                     |

The smallest limit the client can set is S$0.01 [2][3].

## Formats

| Format id | Sent when                                                   | Body       | Attachments | In use       | Evidence            | Sample |
| --------- | ----------------------------------------------------------- | ---------- | ----------- | ------------ | ------------------- | ------ |
| `alert`   | PayNow, NETS QR, transfer, bill, card, reversal, ATM cash   | HTML       | not shown   | seen 2026    | `real` [4][5][6]    | [`testdata/sg-uob/alert`](../../testdata/sg-uob/alert) |
| result of a FAST transfer | `UOB-Your FAST funds transfer to … is successful` | HTML  | not shown  | seen 2026-08 | `real` [4]          | none, unsupported: the mail has no sum |
| GIRO and standing orders | payment, and a reminder 3 days before [3]    | unknown    | unknown     | offered 2026 | none                | none, unsupported |
| cheque, demand draft, cashier's order | [1]                             | unknown    | unknown     | offered 2026 | none                | none, unsupported |
| card bill received, low credit limit | [1]                              | unknown    | unknown     | offered 2026 | none                | none, unsupported |
| failed for money lock | the sum is above what the client left free [1]  | unknown    | unknown     | offered 2026 | none                | none, unsupported |

### alert

```
You made a PayNow transfer of SGD 20.00 to TEST MERCHANT SG (UEN ending 0000) on your a/c ending 0000 at 6:57PM SGT, 27 Aug 26.
You made a NETS QR payment of SGD 1.50 to TEST MERCHANT SG on your a/c ending 0000 at 8:40AM SGT, 11 Aug 26.
You made/scheduled a funds transfer(s) of SGD 500.00 to TEST BANK a/c ending 0000 from your a/c ending 0000 at 9:34AM SGT, 24 Mar 26.
You made/scheduled a bill payment(s) of SGD 357.76 to UOB Cards on your a/c ending 3333 at 3:23PM SGT, 13 Sep 26. Bill ref: ending 4444.
An ATM cash withdrawal of SGD 50.00 was made on your UOB account ending with 0000 at 12:26PM 26 Aug 26, SGT.
A transaction of SGD 64.00 was made with your UOB Card ending 4444 on 07/11/26 at SAMPLE MART.
The 1st transaction of SGD 33.80 was made with your UOB Card ending 4444 on 18/10/26 at Example Taxi Pte Ltd.
A transaction of 14.70 SGD made with your UOB card ending 4444 on 29 Oct 26, 8:20PM at Grab* A-SAMPLE0001 has been reversed.
```

| Text                                    | Field                                                                           |
| --------------------------------------- | ------------------------------------------------------------------------------- |
| `You made a …`, `An ATM cash withdrawal` | `booked` debit, the kind goes to `description`                                  |
| `You made/scheduled a …`                | `pending` debit: the money can still be on the account                          |
| `transaction … was made with your UOB Card` | `pending` debit; the day has no time                                        |
| `has been reversed`                     | `pending` credit; the time is that of the mail, not of the purchase             |
| `a/c ending`, `account ending with`     | `account`                                                                       |
| `UOB Card ending`                       | `card`                                                                          |
| `to TEST BANK a/c ending 0000`          | `counterpartyBank`, `counterpartyAccount`                                       |
| `to …`, `at …`                          | `counterpartyName`; the UEN or mobile number in brackets is left out            |
| `Bill ref: ending 4444`                 | not read, it is only a part of the reference                                    |

Subjects: `UOB Personal Internet Banking Notification Alerts`, `UOB - First transaction made on your card`,
`Your transaction has been reversed` [5][6].

## Gaps

- A card payment in another currency, a refund that is not a reversal and money that came in: no mail found. For incoming PayNow the bank
  ended the SMS in March 2023 [1] and does not say whether it sends an e-mail.
- Text of the unsupported kinds. Searched GitHub, see [implementations](../research/implementations-world.md).

## Sources

Read 2026-12-26.

1. <https://www.uob.com.sg/personal/digital-banking/pib/changes-to-sms-alerts.html>
2. <https://www.uob.com.sg/personal/cards/services/card-alerts.html>
3. Form BR-356/F (R4.25): <https://www.uob.com.sg/web-resources/personal/pdf/personal/useful/personal-resource/others/change-sms-alerts.pdf>
4. <https://github.com/thelogicmatrix/actual-mail/tree/513083bb0bb357c821e7d513789c7cd36921f84d/test/fixtures/uob-sg>
5. <https://github.com/shyamsundar2007/lunchsync-sg/blob/e056b6b20f9ba026747aceb242df5718b880c833/tests/test_card_alerts.py>
6. <https://github.com/delishad21/fortuna/tree/2a8a92091eca7d9d7c741466e4a28fe9d517d896/services/data-service/src/modules/email-ingest/fixtures/uob>
7. DNS answers for `uobgroup.com`
