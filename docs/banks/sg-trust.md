# Trust Bank (sg-trust)

| Fact      | Value                                                                                                   |
| --------- | ------------------------------------------------------------------------------------------------------- |
| Country   | SG                                                                                                      |
| Service   | "instant push and email notifications" for all account activity [2]                                     |
| State     | active                                                                                                  |
| Senders   | domain `trustbank.sg`, the address is not known [3]; SPF `-all`, DMARC `p=reject` [4]                   |
| Languages | English                                                                                                 |
| Checked   | 2026-12-26                                                                                              |

## Switching it on

Nothing to switch on: the bank sends push and e-mail for all activity. The address is kept in Trust App → Profile → Settings →
Personal details [2]. Notifications cannot be disabled in the first 12 hours after a login from a new device [2]. No limit is mentioned.

## Formats

| Format id | Sent when                                                    | Body | Attachments | In use                | Evidence   | Sample |
| --------- | ------------------------------------------------------------ | ---- | ----------- | --------------------- | ---------- | ------ |
| `alert`   | card payment, its cancellation or refund, transfers in and out | HTML | not shown  | seen 2025-07 to 2026-10 | `real` [3] | [`testdata/sg-trust/alert`](../../testdata/sg-trust/alert) |
| suspicious transfer | a transfer waits up to 24 hours for the client [2]  | unknown | unknown  | offered 2026          | none       | none, unsupported |

### alert

One sentence says everything. The lines are the kinds that were seen:

```
You've spent SGD 12.34 at TEST MERCHANT SG on 02 Aug 2025 03:09SGT with Trust Link card.
You've spent GBP 34.56 using Trust Link card at TEST MERCHANT GB on 08 Jul 2025 16:48SGT.
You've spent SGD 99.99 at TEST MERCHANT DE with Trust Link card on 25 Jul 2025 00:02GMT+08:00.
We've cancelled your purchase of SGD 90.12 at TEST MERCHANT SG on 18 Oct 2025 02:08SGT with Trust Link card.
We've refunded SGD 22.33 from TEST MERCHANT SG to your Trust card on 06 Sep 2025 20:32SGT.
We've partially reversed your purchase at TEST MERCHANT SG on 22 Nov 2025 11:52GMT+08:00. SGD 1.70 is released to your Trust Link card.
You've received a PayNow transfer of SGD 56.78 from TEST COUNTERPARTY on 09 Jul 2025 14:46 SGT.
You have received SGD 67.89 from TEST BANK A/C ending 0000 on 06 Jul 2025 16:59 SGT.
Your PayNow transfer of SGD 45.67 from A/C ending 0000 to TEST COUNTERPARTY on 07 Jul 2025 02:36 SGT is successful.
Your Own Account Transfer of S$ 89.01 from A/C ending 0000 to TEST POT on 13 Jul 2025 17:50 SGT is successful.
Your transaction of SGD 45.67 from A/C ending 0000 to TEST BILLER LIMITED TRUST-TESTREF on 30 Oct 2026 00:48 SGT is successful.
A local transfer of SGD 78.90 from A/C ending 0000 to TEST BANK A/C ending 0000 on 26 Jul 2025 14:47 SGT is successful.
```

| Text                                                  | Field                                                                     |
| ----------------------------------------------------- | ------------------------------------------------------------------------- |
| `You've spent`                                        | `pending` debit, a card payment                                           |
| `cancelled`, `refunded`, `partially reversed`         | `pending` credit, the word goes to `description`                          |
| `received`                                            | `booked` credit                                                           |
| `is successful`                                       | `booked` debit; the kind before `of` goes to `description`                |
| `SGD 12.34`, `S$ 89.01`                              | `amount`, `currency`; `S$` is SGD                                        |
| `on 02 Aug 2025 03:09SGT`, `GMT+08:00`                | `date`                                                                    |
| `from A/C ending 0000` of a payment out               | `account`                                                                 |
| `BANK A/C ending 0000` of the other side              | `counterpartyBank`, `counterpartyAccount`                                 |
| merchant, person, biller, savings pot                 | `counterpartyName`; the reference of a bill stands behind it without a label |

A card payment names the kind of the card, not its number, so there is no `card`.
A payment in another currency can state the foreign sum alone, as the one in GBP does.

## Gaps

- The exact sender, the subjects and the line breaks of the mail: the source gives the text only [3].
- A later mail about a cancelled purchase has no number that would join it with the first one.
- The kinds and the sender on a page of the bank. Searched the security page [1], which names push only, the page [2], announcements and the
  FAQ pages; the answers of the FAQ load with JavaScript and were not read.

## Sources

Read 2026-12-26.

1. <https://trustbank.sg/security/>
2. <https://trustbank.sg/srf/>
3. <https://github.com/thelogicmatrix/actual-mail/tree/513083bb0bb357c821e7d513789c7cd36921f84d/test/fixtures/trust-sg>
4. DNS answers for `trustbank.sg`
