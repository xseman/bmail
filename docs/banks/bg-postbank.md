# Postbank, Eurobank Bulgaria (bg-postbank)

| Fact      | Value                                                                                                                 |
| --------- | --------------------------------------------------------------------------------------------------------------------- |
| Country   | BG                                                                                                                    |
| Service   | mail about a credit card payment, no name found; "известия" (notices) of the internet bank are another service [1]    |
| State     | active, last mail seen 2026-02 [5]                                                                                    |
| Senders   | `statements@postbank.bg` [5]; SPF `-all`, DMARC `p=quarantine` [6]                                                    |
| Languages | Bulgarian, with the same sentence in English below it [5]                                                             |
| Checked   | 2026-12-26                                                                                                            |

## Switching it on

How the credit card mail is switched on was not found. What the bank writes about notices:

| Place                          | Tells                                                                                                     |
| ------------------------------ | --------------------------------------------------------------------------------------------------------- |
| Postbank Web → Настройки на известия | events by push or to the registered e-mail; the page does not list them [1]                          |
| manual for companies           | the same screen: sign-in, profile, executed transfers, utility bills [2]                                  |
| price list                     | "SMS или друго електронно съобщение" for cash operations and transfers EUR 0.06, for a debit card payment EUR 0.09 [3] |
| terms for a credit card        | the client can ask for messages to a mobile number; the monthly statement comes by e-mail for free [4]    |

## Formats

| Format id | Sent when               | Body | Attachments | In use             | Evidence   | Sample |
| --------- | ----------------------- | ---- | ----------- | ------------------ | ---------- | ------ |
| `card`    | credit card payment     | text | none seen   | seen 2025-11, 2026-02 | `real` [5] | [`testdata/bg-postbank/card`](../../testdata/bg-postbank/card) |
| refused payment | subject with `Неуспешна` | unknown | unknown | 2025, 2026 | none, the subject is in the parser [5] | none, unsupported |
| refund    | subject with `Успешно възстановена сума` | unknown | unknown | 2025, 2026 | none, the subject is in the parser [5] | none, unsupported |
| executed transfer | chosen in Настройки на известия [2] | unknown | unknown | offered 2025 | none | none, unsupported |
| monthly statement of a credit card | once a month [4] | unknown | unknown | offered 2026 | none | none, unsupported |

### card

```
Успешна трансакция с кредитна карта от Пощенска банка Mastercard World Premium XX-1234 на стойност 665.15 BGN в MR. BRICOLAGE SOFIA 3\MR. BRICOLAGE SOFI на 07.11.2025 20:03:38

Successfull transaction with Postbank credit card Mastercard World Premium XX-1234 for amount 665.15 BGN at MR. BRICOLAGE SOFIA 3\MR. BRICOLAGE SOFI. 07.11.2025 20:03:38
```

| Text                              | Field                                                                                  |
| --------------------------------- | -------------------------------------------------------------------------------------- |
| `трансакция с кредитна карта`     | `description`; pending debit, the bank reports the authorisation                       |
| `XX-1234`                         | `card`; the product name before it is not in the model                                 |
| `на стойност`                     | `amount`, `currency`: decimal dot, space between thousands (`4 600.00 EUR`)            |
| `в`                               | `counterpartyName`, as printed: the merchant stands there twice with `\` between       |
| `на 07.11.2025 20:03:38`          | `date`                                                                                 |

The English sentence repeats the same payment and is not read. It can be missing. "Successfull" is the bank's spelling.
The amount was in BGN in 2025 and in EUR in 2026. A merchant with a line break is refused: nothing tells which date is the bank's.

## Gaps

- How to switch the mail on, and its fee. Searched the pages and manuals [1][2], the price list [3], the terms for debit cards and for one
  credit card [4], and the list of coming changes.
- The bank's pages do not name the sender.
- Text of the refund and of the refused payment. Searched GitHub, see [implementations](../research/implementations-world.md).

## Sources

Read 2026-12-26.

1. <https://www.postbank.bg/digitalno-bankirane/internet-bankirane/>
2. <https://www.postbank.bg/-/media/Files_2025/Manual_IB_Corporate.pdf>, file from 2025-01-10
3. <https://www.postbank.bg/dokumenti/tarifa-za-fizicheski-litsa/tarifa-za-fizicheski-litsa-2026-10-06-v1/>, in force 2026-10-06
4. Terms for American Express Green, in force 2026-01-01: <https://www.postbank.bg/-/media/GTC_AmExGreen_01012026.pdf>
5. <https://github.com/ZdravkoD/toshl-integration/blob/dd91877a0a89e287c98b6227ca2b9adc720bc738/POSTBANK_SETUP.md>, mails in <https://github.com/ZdravkoD/toshl-integration/blob/dd91877a0a89e287c98b6227ca2b9adc720bc738/tests/run-tests.js>, subjects in <https://github.com/ZdravkoD/toshl-integration/blob/dd91877a0a89e287c98b6227ca2b9adc720bc738/gas/Code.js#L1301-L1335>
6. DNS answers for `postbank.bg`
