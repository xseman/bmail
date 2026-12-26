# Comgate (cz-comgate)

| Fact           | Value                                                                                         |
| -------------- | --------------------------------------------------------------------------------------------- |
| Country, codes | CZ, code 8620 in the ČNB list, no BIC there [1]                                               |
| Service        | payment gateway and terminals; e-mail notices for merchants [2]                               |
| State          | active                                                                                        |
| Senders        | `payments@comgate.cz`; statements and errors from `platby-podpora@comgate.cz` [2][3]; SPF published, DMARC `p=none`, DKIM selector `google` [4] |
| Languages      | the published mails are in Czech                                                              |
| Checked        | 2026-12-26                                                                                    |

Comgate is a gateway, not the merchant's bank. A confirmed payment reaches the merchant's account later, in one bulk transfer with Comgate's
own variable symbol [3]. Its mails are therefore `pending`, never `booked`.

The help moved to `help.comgate.eu`, the senders did not: every address it names ends in `comgate.cz`. The domain `comgate.eu` has the same
mail server, an SPF record of its own and a DKIM key under `google` [4], so it could send, but no source shows a mail from it.

## Switching it on

Client Portal → Služby → Platební brány → Detail (Services → Checkouts) [2]:

| Field                        | Mail                                                   |
| ---------------------------- | ------------------------------------------------------ |
| Notification e-mail          | payment and refund; nothing is sent when it is empty   |
| Statements and billing e-mail | statements, cannot be turned off                      |

## Formats

| Format id   | Sent when                                        | Body    | Attachments | In use       | Evidence    | Sample |
| ----------- | ------------------------------------------------ | ------- | ----------- | ------------ | ----------- | ------ |
| `payment`   | a payment ended as confirmed or cancelled        | text    | none [2]    | seen 2024    | `published` for confirmed, `inferred` for cancelled | [`testdata/cz-comgate/payment`](../../testdata/cz-comgate/payment) |
| `refund`    | a refund was entered                             | text    | none [2]    | seen 2022    | `published` | [`testdata/cz-comgate/refund`](../../testdata/cz-comgate/refund) |
| `statement` | every day with a payout, and every month [3]     | unknown | CSV, ABO and PDF [3] | offered 2026 | `published` for the files, none for the mail | none, the files are linked in [3] |

### payment

```
Klient: testovaci-obchod.example
Plátce: obchod@testovaci-obchod.example
Částka: 905,00 Kč
Potvrzeno

Popis: 24010001
Datum: 16.1.2024 23:03:24
ID ComGate: AB12-CD34-EF56
Variabilní symbol plátce: 900000001
ID klienta: 24010002
```

| Label                       | Field                                                                           |
| --------------------------- | ------------------------------------------------------------------------------- |
| `Klient`, `Plátce`          | shop and the payer's e-mail, not in the model                                   |
| `Částka`                    | `amount`, `currency` (`Kč` is CZK)                                              |
| `Potvrzeno`                 | paid by the customer, status `pending`; `Zrušeno`, for example an expired payment, is `rejected` |
| `Popis`                     | `message`, the description that the shop gave                                   |
| `Datum`                     | `date`                                                                          |
| `Variabilní symbol plátce`  | `vs`, the symbol of the customer's payment to Comgate                           |
| `ID ComGate`, `ID klienta`  | `bankReference`; `ID klienta` is the shop's own id, not in the model            |

Subject: `Platba - <shop> - Potvrzeno - <id>` in the picture. The text of the help has `Platba - www.urlobchodu.cz - Potvrzeno` in Czech and
`… - Potvrzená` in English, and calls the other state `Zrušeno` [2].

### refund

```
z obchodu testovaci-obchod.example byla zadána refundace ve výši 10,00 Kč.

Detaily o refundaci:

Datum žádosti: 5.5.2022 10:51:33
Comgate ID: AB12-CD34-EF56
ID od klienta: 1000001
VS platby: 400000001
Refundaci zadal: Comgate
```

| Label                                               | Field                                     |
| --------------------------------------------------- | ----------------------------------------- |
| `byla zadána refundace ve výši`                     | `amount`, a debit, status `pending`       |
| `Datum žádosti`                                     | `date`                                    |
| `VS platby`                                         | `vs`                                      |
| `Comgate ID`, `ID od klienta`, `Refundaci zadal`    | `bankReference`, the same as the payment; the rest is not in the model|

### statement

Subjects: `Bankovní převod var. symbol: <shop>` every day, `Comgate | PDF výpisy k bankovním převodům` every month [3].

The ABO file is in windows-1250. Each payment is a `075` record followed by one for its fee, `CG poplatek platba`; another variant sums the
fees [3].

## Gaps

- The mail of a cancelled payment and the mail around a statement; English and Slovak mails.
- The payer gets a mail too, `Z obchodu … jsme přijali požadavek k provedení platby ve výši …` [5]. It is a request to pay, not a movement.
- The help says that a technical error comes from `platby-podpora@comgate.cz`, its picture shows `payments@comgate.cz` [2].

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://help.comgate.eu/docs/e-mailove-notifikace-pro-obchodnika>, updated 2026-10-29; English <https://help.comgate.eu/docs/en/notifications-for-merchants>
3. <https://help.comgate.eu/docs/platby-a-vypisy>, updated 2026-10-30; English <https://help.comgate.eu/docs/en/payments-and-statements>
4. DNS answers for `comgate.cz` and `comgate.eu`
5. <https://help.comgate.eu/docs/e-mailove-notifikace-pro-platce>
